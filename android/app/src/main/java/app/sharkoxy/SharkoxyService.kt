package app.sharkoxy

import android.content.Intent
import android.net.VpnService
import android.os.ParcelFileDescriptor
import android.util.Log
import hev.htproxy.TProxyService
import org.json.JSONObject
import java.io.File
import java.net.HttpURLConnection
import java.net.URL
import java.security.KeyStore
import android.util.Base64
import kotlin.concurrent.thread

/**
 * Runs the Sharkoxy backend (the same Go program as on Windows) and the sing-box engine as child processes,
 * and turns the phone's traffic into a VPN tunnel that feeds sing-box.
 */
class SharkoxyService : VpnService() {
    companion object {
        const val TAG = "Sharkoxy"
        const val UI_PORT = 17800
        const val ACTION_NEED_PERMISSION = "app.sharkoxy.NEED_VPN_PERMISSION"

        @Volatile var ready = false
        @Volatile var needPermission = false
        @Volatile var instance: SharkoxyService? = null
    }

    private var backend: Process? = null
    private var tun: ParcelFileDescriptor? = null
    private var tunPort = 0
    @Volatile private var alive = true

    override fun onCreate() {
        super.onCreate()
        instance = this
        alive = true
        thread(name = "sharkoxy-main") { run() }
    }

    override fun onStartCommand(intent: Intent?, flags: Int, startId: Int) = START_STICKY

    override fun onRevoke() {
        // the user switched the VPN off from the system settings
        stopTun()
        post("/api/disconnect")
        super.onRevoke()
    }

    override fun onDestroy() {
        alive = false
        instance = null
        stopTun()
        backend?.destroy()
        ready = false
        super.onDestroy()
    }

    private fun run() {
        try {
            quitOldBackend()
            startBackend()
            while (alive) {
                val st = state()
                ready = st != null
                if (st != null) sync(st.optString("proxy", ""))
                if (backend?.isAlive == false && alive) {
                    Log.w(TAG, "backend stopped, starting it again")
                    ready = false
                    startBackend()
                }
                Thread.sleep(1000)
            }
        } catch (e: InterruptedException) {
        } catch (e: Exception) {
            Log.e(TAG, "main loop", e)
        }
    }

    private fun startBackend() {
        val lib = applicationInfo.nativeLibraryDir
        val data = File(filesDir, "data").apply { mkdirs() }
        val pb = ProcessBuilder("$lib/libsharkoxy.so", "-nobrowser")
        pb.environment().apply {
            put("SHARKOXY_ANDROID", "1")
            put("SHARKOXY_DATA", data.path)
            put("SHARKOXY_CORE", "$lib/libsingbox.so")
            put("SHARKOXY_TOKEN", Prefs.token(this@SharkoxyService))
            put("SHARKOXY_GATE", Prefs.gate(this@SharkoxyService))
            put("HOME", filesDir.path)
            put("TMPDIR", cacheDir.path)
            // a plain Linux program does not find Android's certificate store, so hand it one
            put("SSL_CERT_FILE", caBundle().path)
            put("SSL_CERT_DIR", "/apex/com.android.conscrypt/cacerts:/system/etc/security/cacerts")
        }
        pb.redirectErrorStream(true)
        pb.redirectOutput(File(filesDir, "backend.log"))
        backend = pb.start()
    }

    /** Writes all trusted root certificates of the phone as one PEM file. */
    private fun caBundle(): File {
        val f = File(filesDir, "cacert.pem")
        try {
            val ks = KeyStore.getInstance("AndroidCAStore").apply { load(null) }
            val sb = StringBuilder()
            for (alias in ks.aliases()) {
                val cert = ks.getCertificate(alias) ?: continue
                sb.append("-----BEGIN CERTIFICATE-----\n")
                sb.append(Base64.encodeToString(cert.encoded, Base64.NO_WRAP).chunked(64).joinToString("\n"))
                sb.append("\n-----END CERTIFICATE-----\n")
            }
            if (sb.isNotEmpty()) f.writeText(sb.toString())
        } catch (e: Exception) {
            Log.e(TAG, "certificates", e)
        }
        return f
    }

    /** A backend left over from a previous run would hold the port: ask it to quit first. */
    private fun quitOldBackend() {
        if (post("/_quit", true) != null) Thread.sleep(900)
    }

    private fun http(path: String, method: String, ext: Boolean = false): String? = try {
        val c = URL("http://127.0.0.1:$UI_PORT$path").openConnection() as HttpURLConnection
        c.requestMethod = method
        c.connectTimeout = 800
        c.readTimeout = 2500
        c.setRequestProperty("X-Token", Prefs.token(this))
        if (ext) c.setRequestProperty("X-Sharkoxy", "1")
        if (method == "POST") { c.doOutput = true; c.outputStream.use { it.write("{}".toByteArray()) } }
        if (c.responseCode == 200) c.inputStream.bufferedReader().readText() else null
    } catch (e: Exception) { null }

    private fun post(path: String, ext: Boolean = false) = http(path, "POST", ext)

    private fun state(): JSONObject? = try { http("/api/state", "GET")?.let { JSONObject(it) } } catch (e: Exception) { null }

    /** proxy = "127.0.0.1:7890" while the engine runs, empty when disconnected. */
    private fun sync(proxy: String) {
        val port = proxy.substringAfterLast(':', "").toIntOrNull() ?: 0
        if (port == 0) {
            if (tun != null) stopTun()
            return
        }
        if (tun != null && tunPort == port) return
        if (tun != null) stopTun()
        if (VpnService.prepare(this) != null) {
            needPermission = true
            sendBroadcast(Intent(ACTION_NEED_PERMISSION).setPackage(packageName))
            return
        }
        needPermission = false
        startTun(port)
    }

    private fun startTun(port: Int) {
        val pfd = Builder()
            .setSession("Sharkoxy")
            .setMtu(8500)
            .addAddress("198.18.0.1", 32)
            .addAddress("fc00::1", 128)
            .addRoute("0.0.0.0", 0)
            .addRoute("::", 0)
            .addDnsServer("198.18.0.2")
            .addDisallowedApplication(packageName) // our own traffic (backend, sing-box) goes straight out
            .establish() ?: return
        val cfg = File(filesDir, "tunnel.yml")
        cfg.writeText(
            """
            tunnel:
              mtu: 8500
              ipv4: 198.18.0.1
              ipv6: 'fc00::1'
            socks5:
              port: $port
              address: 127.0.0.1
              udp: 'udp'
            mapdns:
              address: 198.18.0.2
              port: 53
              network: 100.64.0.0
              netmask: 255.192.0.0
              cache-size: 10000
            misc:
              log-level: warn
            """.trimIndent()
        )
        try {
            TProxyService.TProxyStartService(cfg.path, pfd.fd)
            tun = pfd
            tunPort = port
        } catch (e: Throwable) {
            Log.e(TAG, "tunnel", e)
            pfd.close()
        }
    }

    private fun stopTun() {
        val t = tun ?: return
        tun = null
        tunPort = 0
        try { TProxyService.TProxyStopService() } catch (e: Throwable) { Log.e(TAG, "stop tunnel", e) }
        try { t.close() } catch (e: Exception) {}
    }
}
