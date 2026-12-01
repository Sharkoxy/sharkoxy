package app.sharkoxy

import android.content.Context
import java.security.SecureRandom

/** Two random secrets made on first start: the API token and the key that lets only this app open the local page. */
object Prefs {
    private fun secret(ctx: Context, name: String): String {
        val p = ctx.getSharedPreferences("sharkoxy", Context.MODE_PRIVATE)
        p.getString(name, null)?.let { return it }
        val b = ByteArray(16).also { SecureRandom().nextBytes(it) }
        val s = b.joinToString("") { "%02x".format(it) }
        p.edit().putString(name, s).apply()
        return s
    }

    fun token(ctx: Context) = secret(ctx, "token")
    fun gate(ctx: Context) = secret(ctx, "gate")
}
