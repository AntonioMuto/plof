package app.plof.game.core.data

import android.content.Context
import androidx.core.content.edit
import app.plof.game.BuildConfig
import java.security.SecureRandom

/**
 * Impostazioni e sessione salvate sul telefono. Per ora l'accesso è di prova: l'app crea un
 * identificativo casuale al primo avvio e lo riusa, così ogni telefono è un giocatore.
 */
class Settings(context: Context) {
    private val prefs = context.getSharedPreferences("plof", Context.MODE_PRIVATE)

    var apiUrl: String
        get() = prefs.getString(KEY_API, null) ?: BuildConfig.API_URL
        set(v) = prefs.edit { putString(KEY_API, v.trim().trimEnd('/')) }

    var gameLang: String
        get() = prefs.getString(KEY_LANG, null) ?: defaultLang()
        set(v) = prefs.edit { putString(KEY_LANG, v) }

    var soundOn: Boolean
        get() = prefs.getBoolean(KEY_SOUND, true)
        set(v) = prefs.edit { putBoolean(KEY_SOUND, v) }

    var musicOn: Boolean
        get() = prefs.getBoolean(KEY_MUSIC, true)
        set(v) = prefs.edit { putBoolean(KEY_MUSIC, v) }

    @get:Synchronized @set:Synchronized
    var accessToken: String?
        get() = prefs.getString(KEY_ACCESS, null)
        set(v) = prefs.edit { putString(KEY_ACCESS, v) }

    @get:Synchronized @set:Synchronized
    var refreshToken: String?
        get() = prefs.getString(KEY_REFRESH, null)
        set(v) = prefs.edit { putString(KEY_REFRESH, v) }

    /** Identificativo dell'utente di prova (32 caratteri esadecimali), creato una volta sola. */
    val testUserId: String
        @Synchronized get() = prefs.getString(KEY_TEST_ID, null) ?: run {
            val b = ByteArray(16).also { SecureRandom().nextBytes(it) }
            val id = "plof" + b.joinToString("") { "%02x".format(it) }
            prefs.edit { putString(KEY_TEST_ID, id) }
            id
        }

    fun clearSession() = prefs.edit { remove(KEY_ACCESS); remove(KEY_REFRESH) }

    private fun defaultLang() = if (java.util.Locale.getDefault().language == "it") "it" else "en"

    companion object {
        private const val KEY_API = "api_url"
        private const val KEY_LANG = "game_lang"
        private const val KEY_ACCESS = "access_token"
        private const val KEY_REFRESH = "refresh_token"
        private const val KEY_TEST_ID = "test_user_id"
        private const val KEY_SOUND = "sound_on"
        private const val KEY_MUSIC = "music_on"
    }
}
