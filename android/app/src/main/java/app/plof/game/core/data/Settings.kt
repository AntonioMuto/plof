package app.plof.game.core.data

import android.content.Context
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.core.content.edit
import app.plof.game.BuildConfig
import kotlinx.serialization.builtins.MapSerializer
import kotlinx.serialization.builtins.nullable
import kotlinx.serialization.builtins.serializer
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

    /** Volume degli effetti, 0..1 (0 = spenti). */
    var sfxVolume: Float
        get() = prefs.getFloat(KEY_SFX_VOL, if (prefs.getBoolean(KEY_SOUND, true)) 0.8f else 0f)
        set(v) = prefs.edit { putFloat(KEY_SFX_VOL, v.coerceIn(0f, 1f)) }

    /** Volume della musica, 0..1 (0 = spenta). */
    var musicVolume: Float
        get() = prefs.getFloat(KEY_MUSIC_VOL, if (prefs.getBoolean(KEY_MUSIC, true)) 0.6f else 0f)
        set(v) = prefs.edit { putFloat(KEY_MUSIC_VOL, v.coerceIn(0f, 1f)) }

    /** Lingua dell'interfaccia: "it", "en" oppure "" per seguire quella del telefono. */
    var uiLang: String
        get() = prefs.getString(KEY_UI_LANG, "") ?: ""
        set(v) = prefs.edit(commit = true) { putString(KEY_UI_LANG, v) }

    /** Oggetti equipaggiati (slot → id), copia locale di quanto dice il server. */
    var equipped: Map<String, String?>
        get() = prefs.getString(KEY_EQUIPPED, null)?.let { text ->
            runCatching { PlofJsonMap.decode(text) }.getOrNull()
        } ?: emptyMap()
        set(v) = prefs.edit { putString(KEY_EQUIPPED, PlofJsonMap.encode(v)) }

    var vibration: Boolean
        get() = prefs.getBoolean(KEY_VIBRATION, true)
        set(v) = prefs.edit { putBoolean(KEY_VIBRATION, v) }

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

    private fun defaultLang() = when (uiLang) {
        "it", "en" -> uiLang
        else -> if (java.util.Locale.getDefault().language == "it") "it" else "en"
    }

    companion object {
        private const val KEY_API = "api_url"
        private const val KEY_LANG = "game_lang"
        private const val KEY_ACCESS = "access_token"
        private const val KEY_REFRESH = "refresh_token"
        private const val KEY_TEST_ID = "test_user_id"
        private const val KEY_SOUND = "sound_on"
        private const val KEY_MUSIC = "music_on"
        private const val KEY_SFX_VOL = "sfx_volume"
        private const val KEY_MUSIC_VOL = "music_volume"
        private const val KEY_VIBRATION = "vibration"
        private const val KEY_UI_LANG = "ui_lang"
        private const val KEY_EQUIPPED = "equipped"

        /** Lingua dell'interfaccia letta prima che l'app sia pronta (attachBaseContext). */
        fun uiLang(context: Context): String =
            context.getSharedPreferences("plof", Context.MODE_PRIVATE).getString(KEY_UI_LANG, "") ?: ""
    }
}

private object PlofJsonMap {
    private val ser = MapSerializer(String.serializer(), String.serializer().nullable)

    fun decode(text: String): Map<String, String?> = app.plof.game.core.network.PlofJson.decodeFromString(ser, text)
    fun encode(map: Map<String, String?>): String = app.plof.game.core.network.PlofJson.encodeToString(ser, map)
}

val LocalSettings = staticCompositionLocalOf<Settings> { error("Settings non fornito") }
