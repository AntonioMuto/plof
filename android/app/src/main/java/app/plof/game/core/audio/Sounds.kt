package app.plof.game.core.audio

import android.content.Context
import android.media.AudioAttributes
import android.media.AudioManager
import android.media.MediaPlayer
import android.media.SoundPool
import androidx.annotation.RawRes
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import app.plof.game.R
import app.plof.game.core.data.Settings
import kotlinx.coroutines.Job
import kotlinx.coroutines.MainScope
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import kotlin.math.pow

enum class Sfx(@param:RawRes val res: Int, val volume: Float) {
    Drop(R.raw.sfx_drop, 0.55f),
    Auto(R.raw.sfx_auto, 0.5f),
    Note(R.raw.sfx_note, 0.4f),
    Valid(R.raw.sfx_valid, 0.7f),
    ValidBig(R.raw.sfx_valid_big, 0.75f),
    Duplicate(R.raw.sfx_duplicate, 0.55f),
    Invalid(R.raw.sfx_invalid, 0.55f),
    Count(R.raw.sfx_count, 0.6f),
    Go(R.raw.sfx_go, 0.65f),
    Tick(R.raw.sfx_tick, 0.45f),
    Heart(R.raw.sfx_heart, 0.5f),
    End(R.raw.sfx_end, 0.6f),
    Result(R.raw.sfx_result, 0.65f),
    Tap(R.raw.sfx_tap, 0.45f),
}

enum class Music(@param:RawRes val res: Int, val volume: Float) {
    Menu(R.raw.music_menu, 0.32f),
    Game(R.raw.music_game, 0.26f),
}

/**
 * Suoni e musica. Gli effetti passano da SoundPool (latenza minima, più voci insieme); la musica
 * è un MediaPlayer in loop con dissolvenze. Tutto segue le preferenze salvate e si ferma quando
 * l'app va in secondo piano.
 */
class Sounds(private val context: Context, private val settings: Settings) {
    private val pool = SoundPool.Builder()
        .setMaxStreams(10)
        .setAudioAttributes(
            AudioAttributes.Builder()
                .setUsage(AudioAttributes.USAGE_GAME)
                .setContentType(AudioAttributes.CONTENT_TYPE_SONIFICATION)
                .build(),
        )
        .build()
    private val musicAttrs = AudioAttributes.Builder()
        .setUsage(AudioAttributes.USAGE_GAME)
        .setContentType(AudioAttributes.CONTENT_TYPE_MUSIC)
        .build()
    private val am = context.getSystemService(Context.AUDIO_SERVICE) as AudioManager
    private val ids = Sfx.entries.associateWith { pool.load(context, it.res, 1) }
    private val scope = MainScope()

    var sfxVolume by mutableStateOf(settings.sfxVolume)
        private set
    var musicVolume by mutableStateOf(settings.musicVolume)
        private set

    private var track: Music? = null // brano richiesto dalla schermata
    private var player: MediaPlayer? = null
    private var playing: Music? = null
    private var foreground = true
    private var fadeJob: Job? = null
    private var duck = 1f

    fun play(s: Sfx, volume: Float = 1f, rate: Float = 1f) {
        if (sfxVolume <= 0f) return
        val v = (s.volume * volume * sfxVolume).coerceIn(0f, 1f)
        pool.play(ids.getValue(s), v, v, 1, 0, rate.coerceIn(0.5f, 2f))
    }

    /** Nota della marimba sulla scala pentatonica: a ogni lettera aggiunta la parola sale. */
    fun note(step: Int) {
        val semis = PENTA[step.coerceIn(0, PENTA.size - 1)]
        play(Sfx.Note, rate = 2f.pow(semis / 12f))
    }

    /** Volume degli effetti, salvato subito nelle preferenze. */
    fun setSfx(v: Float) {
        sfxVolume = v.coerceIn(0f, 1f)
        settings.sfxVolume = sfxVolume
    }

    /** Volume della musica: cambia mentre si muove il cursore, a 0 la musica si ferma. */
    fun setMusic(v: Float) {
        val was = musicVolume
        musicVolume = v.coerceIn(0f, 1f)
        settings.musicVolume = musicVolume
        if ((was > 0f) != (musicVolume > 0f)) update() else applyVolume()
    }

    private fun applyVolume() {
        val p = player ?: return
        val m = playing ?: return
        val v = m.volume * duck * musicVolume
        runCatching { p.setVolume(v, v) }
    }

    /** Il brano della schermata corrente (null = silenzio). */
    fun music(m: Music?) {
        if (track == m) return
        track = m
        update()
    }

    /** Abbassa la musica (es. negli ultimi secondi, per far sentire gli avvisi). */
    fun duck(level: Float) {
        if (duck == level) return
        duck = level
        applyVolume()
    }

    fun onForeground(fg: Boolean) {
        foreground = fg
        update()
    }

    private fun update() {
        // se un'altra app sta già suonando musica, non ci sovrapponiamo
        val want = track.takeIf { musicVolume > 0f && foreground }
        if (want == playing && player?.isPlaying == true) return
        fadeJob?.cancel()
        val old = player
        val oldVol = (playing?.volume ?: 0f) * musicVolume
        player = null
        playing = null
        fadeJob = scope.launch {
            if (old != null) {
                try {
                    for (k in 8 downTo 0) {
                        old.setVolume(oldVol * duck * k / 8, oldVol * duck * k / 8); delay(25)
                    }
                } finally { // anche se un nuovo cambio interrompe la dissolvenza
                    runCatching { old.stop() }
                    old.release()
                }
            }
            if (want == null || (old == null && am.isMusicActive)) return@launch
            val p = MediaPlayer.create(context, want.res, musicAttrs, am.generateAudioSessionId()) ?: return@launch
            p.isLooping = true
            p.setVolume(0f, 0f)
            p.start()
            player = p
            playing = want
            for (k in 1..20) {
                val v = want.volume * duck * musicVolume * k / 20
                p.setVolume(v, v); delay(40)
            }
        }
    }

    companion object {
        // pentatonica di Do su due ottave (SoundPool intona tra metà e doppio della velocità)
        private val PENTA = intArrayOf(-12, -10, -8, -5, -3, 0, 2, 4, 7, 9, 12)
    }
}

val LocalSounds = staticCompositionLocalOf<Sounds> { error("Sounds non fornito") }
