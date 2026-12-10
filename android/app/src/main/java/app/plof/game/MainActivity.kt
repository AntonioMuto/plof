package app.plof.game

import android.app.Application
import android.os.Bundle
import android.graphics.Color
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.lifecycle.viewmodel.compose.viewModel
import androidx.compose.runtime.CompositionLocalProvider
import android.media.AudioManager
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sounds
import app.plof.game.core.data.DictionaryStore
import app.plof.game.core.data.Settings
import app.plof.game.core.network.PlofApi
import app.plof.game.core.ui.theme.PlofTheme
import app.plof.game.feature.game.GameScreen
import app.plof.game.feature.game.GameViewModel
import app.plof.game.feature.home.HomeScreen

/** Contenitore delle dipendenze dell'app (al posto di Hilt finché i moduli sono pochi). */
class PlofApp : Application() {
    val settings by lazy { Settings(this) }
    val api by lazy { PlofApi(settings) }
    val dictionaries by lazy { DictionaryStore(this, api) }
    val sounds by lazy { Sounds(this, settings) }
}

private sealed interface Route {
    data object Home : Route
    data class Game(val lang: String, val key: Long) : Route
}

class MainActivity : ComponentActivity() {
    override fun onCreate(savedInstanceState: Bundle?) {
        // barre di sistema trasparenti con icone chiare: il feltro arriva fino ai bordi
        enableEdgeToEdge(
            statusBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
            navigationBarStyle = SystemBarStyle.dark(Color.TRANSPARENT),
        )
        super.onCreate(savedInstanceState)
        val app = application as PlofApp
        volumeControlStream = AudioManager.STREAM_MUSIC // i tasti del volume regolano il gioco
        setContent {
            CompositionLocalProvider(LocalSounds provides app.sounds) {
            PlofTheme {
                var route by remember { mutableStateOf<Route>(Route.Home) }
                AnimatedContent(route, transitionSpec = { fadeIn(tween(220)) togetherWith fadeOut(tween(180)) }, label = "route") { r ->
                    when (r) {
                        Route.Home -> HomeScreen(app.api, app.settings, app.dictionaries) { lang ->
                            route = Route.Game(lang, System.nanoTime())
                        }
                        is Route.Game -> {
                            val vm: GameViewModel = viewModel(key = "game-${r.key}", factory = GameViewModel.Factory(app.api, app.dictionaries, r.lang))
                            GameScreen(vm) { route = Route.Home }
                        }
                    }
                }
            }
            }
        }
    }

    override fun onStart() {
        super.onStart()
        (application as PlofApp).sounds.onForeground(true)
    }

    override fun onStop() {
        super.onStop()
        (application as PlofApp).sounds.onForeground(false)
    }
}
