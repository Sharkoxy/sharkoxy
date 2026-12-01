package app.sharkoxy

import android.app.Activity
import android.content.BroadcastReceiver
import android.content.ClipboardManager
import android.content.Context
import android.content.Intent
import android.content.IntentFilter
import android.graphics.Color
import android.net.Uri
import android.net.VpnService
import android.os.Build
import android.os.Bundle
import android.os.Handler
import android.os.Looper
import android.view.ViewGroup
import android.webkit.CookieManager
import android.webkit.JavascriptInterface
import android.webkit.WebResourceRequest
import android.webkit.WebView
import android.webkit.WebViewClient
import android.widget.FrameLayout
import android.widget.TextView
import java.net.HttpURLConnection
import java.net.URL
import kotlin.concurrent.thread

class MainActivity : Activity() {
    private lateinit var web: WebView
    private lateinit var splash: TextView
    private val handler = Handler(Looper.getMainLooper())
    private var loaded = false

    private val permReceiver = object : BroadcastReceiver() {
        override fun onReceive(c: Context, i: Intent) = askVpnPermission()
    }

    override fun onCreate(b: Bundle?) {
        super.onCreate(b)
        val root = FrameLayout(this)
        web = WebView(this).apply {
            setBackgroundColor(Color.WHITE)
            settings.javaScriptEnabled = true
            settings.domStorageEnabled = true
            addJavascriptInterface(Bridge(), "SharkoxyApp")
            webViewClient = object : WebViewClient() {
                override fun shouldOverrideUrlLoading(v: WebView, r: WebResourceRequest): Boolean {
                    val u = r.url
                    if (u.host == "127.0.0.1") return false
                    runCatching { startActivity(Intent(Intent.ACTION_VIEW, u)) }
                    return true
                }
            }
        }
        splash = TextView(this).apply {
            text = "Sharkoxy is starting..."
            textSize = 16f
            setTextColor(Color.GRAY)
            gravity = android.view.Gravity.CENTER
        }
        root.addView(web, ViewGroup.LayoutParams(-1, -1))
        root.addView(splash, ViewGroup.LayoutParams(-1, -1))
        setContentView(root)
        startService(Intent(this, SharkoxyService::class.java))
        waitForBackend()
    }

    /** What the page may ask the phone for: the clipboard (the system only allows it from the app itself). */
    inner class Bridge {
        @JavascriptInterface
        fun clipboard(): String {
            val cm = getSystemService(Context.CLIPBOARD_SERVICE) as ClipboardManager
            return cm.primaryClip?.takeIf { it.itemCount > 0 }?.getItemAt(0)?.coerceToText(this@MainActivity)?.toString() ?: ""
        }
    }

    private fun waitForBackend() {
        if (loaded) return
        if (SharkoxyService.ready) {
            loaded = true
            CookieManager.getInstance().setCookie("http://127.0.0.1:${SharkoxyService.UI_PORT}/", "g=${Prefs.gate(this)}")
            CookieManager.getInstance().flush()
            web.loadUrl("http://127.0.0.1:${SharkoxyService.UI_PORT}/")
            splash.visibility = android.view.View.GONE
            handleLink(intent)
        } else handler.postDelayed({ waitForBackend() }, 300)
    }

    override fun onStart() {
        super.onStart()
        val f = IntentFilter(SharkoxyService.ACTION_NEED_PERMISSION)
        if (Build.VERSION.SDK_INT >= 33) registerReceiver(permReceiver, f, Context.RECEIVER_NOT_EXPORTED)
        else registerReceiver(permReceiver, f)
        if (SharkoxyService.needPermission) askVpnPermission()
    }

    override fun onStop() {
        runCatching { unregisterReceiver(permReceiver) }
        super.onStop()
    }

    private fun askVpnPermission() {
        VpnService.prepare(this)?.let { startActivityForResult(it, 1) }
    }

    override fun onNewIntent(i: Intent) {
        super.onNewIntent(i)
        setIntent(i)
        handleLink(i)
    }

    /** sharkoxy://... links from the browser: hand them to the backend, which asks you to confirm. */
    private fun handleLink(i: Intent?) {
        val link = i?.data?.toString() ?: return
        if (!link.startsWith("sharkoxy:")) return
        thread {
            runCatching {
                val c = URL("http://127.0.0.1:${SharkoxyService.UI_PORT}/_import").openConnection() as HttpURLConnection
                c.requestMethod = "POST"
                c.doOutput = true
                c.setRequestProperty("X-Sharkoxy", "1")
                c.setRequestProperty("X-Token", Prefs.token(this))
                c.outputStream.use { it.write("""{"link":${org.json.JSONObject.quote(link)}}""".toByteArray()) }
                c.responseCode
            }
        }
    }

    @Deprecated("fine for a plain Activity")
    override fun onBackPressed() {
        if (web.canGoBack()) web.goBack() else moveTaskToBack(true)
    }
}
