package app.plof.game

import android.app.Application
import android.content.Context
import android.content.res.Configuration
import android.content.res.Resources
import android.graphics.Color
import android.media.AudioManager
import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.SystemBarStyle
import androidx.activity.compose.BackHandler
import androidx.activity.compose.setContent
import androidx.activity.enableEdgeToEdge
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.togetherWith
import androidx.compose.runtime.CompositionLocalProvider
import androidx.compose.runtime.mutableStateListOf
import androidx.compose.runtime.remember
import androidx.lifecycle.viewmodel.compose.viewModel
import java.util.Locale
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sounds
import app.plof.game.core.data.DictionaryStore
import app.plof.game.core.data.LocalSettings
import app.plof.game.core.data.Settings
import app.plof.game.core.network.DailyStatus
import app.plof.game.core.network.PlofApi
import app.plof.game.core.ui.LocalLook
import app.plof.game.core.ui.LookStore
import app.plof.game.core.ui.theme.PlofTheme
import app.plof.game.feature.game.GameKind
import app.plof.game.feature.game.GameScreen
import app.plof.game.feature.game.GameViewModel
import app.plof.game.feature.home.HomeNav
import app.plof.game.feature.home.HomeScreen
import app.plof.game.feature.match.MatchScreen
import app.plof.game.feature.match.MatchesScreen
import app.plof.game.feature.match.NewMatchScreen
import app.plof.game.feature.match.RoundRecapScreen
import app.plof.game.feature.profile.ProfileScreen
import app.plof.game.feature.shop.ShopScreen
import app.plof.game.feature.settings.SettingsScreen
import app.plof.game.feature.social.LeaderboardScreen

/** Contenitore delle dipendenze dell'app (al posto di Hilt finché i moduli sono pochi). */
class PlofApp : Application() {
    val settings by lazy { Settings(this) }
    val api by lazy { PlofApi(settings) }
    val dictionaries by lazy { DictionaryStore(this, api) }
    val sounds by lazy { Sounds(this, settings) }
    val looks by lazy { LookStore(settings) }
}

private sealed interface Route {
    data class Home(val key: Long = 0) : Route
    data object Settings : Route
    data class Leaderboards(val tab: String) : Route
    data object Matches : Route
    data class NewMatch(val mode: String) : Route
    data class Match(val id: String, val key: Long = System.nanoTime()) : Route
    data class Game(val kind: GameKind, val key: Long = System.nanoTime()) : Route
    data class Recap(val matchId: String, val round: Int) : Route
    data object Shop : Route
    data object Profile : Route
}

class MainActivity : ComponentActivity() {
    // la lingua scelta nell'app vale per tutte le risorse dell'attività
    override fun attachBaseContext(newBase: Context) {
        super.attachBaseContext(localized(newBase, Settings.uiLang(newBase)))
    }

    /** Cambio di lingua: si ricrea l'attività e si torna nelle impostazioni. */
    fun applyUiLang() {
        reopenSettings = true
        recreate()
    }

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
            CompositionLocalProvider(
                LocalSounds provides app.sounds, LocalSettings provides app.settings, LocalLook provides app.looks.look,
            ) {
                PlofTheme { Navigation(app, this) }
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

    companion object {
        var reopenSettings = false

        private fun localized(base: Context, lang: String): Context {
            val locale = if (lang.isEmpty()) Resources.getSystem().configuration.locales[0] else Locale.forLanguageTag(lang)
            Locale.setDefault(locale)
            val config = Configuration(base.resources.configuration)
            config.setLocale(locale)
            return base.createConfigurationContext(config)
        }
    }
}

/** Pila delle schermate: si aggiunge andando avanti, si toglie con "indietro". */
@androidx.compose.runtime.Composable
private fun Navigation(app: PlofApp, activity: MainActivity) {
    val stack = remember {
        val start = if (MainActivity.reopenSettings) listOf(Route.Home(), Route.Settings) else listOf(Route.Home())
        MainActivity.reopenSettings = false
        mutableStateListOf<Route>().apply { addAll(start) }
    }
    fun push(r: Route) { stack.add(r) }
    fun pop() {
        if (stack.size > 1) stack.removeAt(stack.lastIndex)
    }
    // al ritorno su una schermata con dati dal server, la si ricrea per ricaricarli
    fun popAndRefresh() {
        pop()
        when (val top = stack.last()) {
            is Route.Match -> stack[stack.lastIndex] = top.copy(key = System.nanoTime())
            is Route.Home -> stack[stack.lastIndex] = Route.Home(System.nanoTime())
            else -> Unit
        }
    }
    fun replace(r: Route) {
        stack[stack.lastIndex] = r
    }
    fun home() {
        stack.clear()
        stack.add(Route.Home(System.nanoTime()))
    }
    BackHandler(enabled = stack.size > 1) { popAndRefresh() }

    val lang = app.settings.gameLang
    AnimatedContent(stack.last(), transitionSpec = { fadeIn(tween(220)) togetherWith fadeOut(tween(180)) }, label = "route") { r ->
        when (r) {
            is Route.Home -> HomeScreen(app.api, app.settings, app.dictionaries, app.looks, object : HomeNav {
                override fun practice(lang: String) = push(Route.Game(GameKind.Practice(lang)))
                override fun daily(lang: String, status: DailyStatus?) =
                    push(if (status?.played == true) Route.Leaderboards("daily") else Route.Game(GameKind.Daily(lang)))
                override fun newMatch(mode: String) = push(Route.NewMatch(mode))
                override fun matches() = push(Route.Matches)
                override fun leaderboards() = push(Route.Leaderboards("daily"))
                override fun settings() = push(Route.Settings)
                override fun shop() = push(Route.Shop)
                override fun profile() = push(Route.Profile)
            })
            Route.Settings -> SettingsScreen(
                app.api, app.settings, onBack = ::popAndRefresh, onServerChanged = ::home, onUiLangChanged = activity::applyUiLang,
            )
            Route.Shop -> ShopScreen(app.api, app.looks, onBack = ::popAndRefresh)
            Route.Profile -> ProfileScreen(app.api, app.looks, onBack = ::popAndRefresh, onShop = { push(Route.Shop) })
            is Route.Recap -> RoundRecapScreen(app.api, r.matchId, r.round, onBack = ::pop, onHome = ::home)
            is Route.Leaderboards -> LeaderboardScreen(app.api, lang, r.tab, onBack = ::popAndRefresh)
            Route.Matches -> MatchesScreen(
                app.api, onBack = ::popAndRefresh,
                onOpen = { push(Route.Match(it)) },
                onNew = { push(Route.NewMatch("bot")) },
            )
            is Route.NewMatch -> NewMatchScreen(app.api, lang, r.mode, onBack = ::pop, onCreated = { replace(Route.Match(it)) })
            is Route.Match -> MatchScreen(app.api, r.id, onBack = ::popAndRefresh, onRecap = { id, n -> push(Route.Recap(id, n)) }) { id, round, l ->
                push(Route.Game(GameKind.MatchRound(id, round, l)))
            }
            is Route.Game -> {
                val vm: GameViewModel = viewModel(key = "game-${r.key}", factory = GameViewModel.Factory(app.api, app.dictionaries, r.kind))
                GameScreen(vm, onExit = ::popAndRefresh, onDailyBoard = { replace(Route.Leaderboards("daily")) })
            }
        }
    }
}
