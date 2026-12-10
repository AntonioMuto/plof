package app.plof.game.feature.home

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.slideInVertically
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.interaction.MutableInteractionSource
import androidx.compose.foundation.interaction.collectIsPressedAsState
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.heightIn
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Bolt
import androidx.compose.material.icons.rounded.CalendarToday
import androidx.compose.material.icons.rounded.ChevronRight
import androidx.compose.material.icons.rounded.Diamond
import androidx.compose.material.icons.rounded.EmojiEvents
import androidx.compose.material.icons.rounded.Group
import androidx.compose.material.icons.rounded.LocalFireDepartment
import androidx.compose.material.icons.rounded.Person
import androidx.compose.material.icons.rounded.School
import androidx.compose.material.icons.rounded.Settings
import androidx.compose.material.icons.rounded.SmartToy
import androidx.compose.material.icons.rounded.SportsEsports
import androidx.compose.material.icons.rounded.Storefront
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.draw.scale
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Music
import app.plof.game.core.audio.Sfx
import app.plof.game.core.data.DictionaryStore
import app.plof.game.core.data.Settings
import app.plof.game.core.network.DailyStatus
import app.plof.game.core.network.PlofApi
import app.plof.game.core.network.UserDto
import app.plof.game.core.ui.ErrorRetry
import app.plof.game.core.ui.FeltBackground
import app.plof.game.core.ui.LocalLook
import app.plof.game.core.ui.LookStore
import app.plof.game.core.ui.Portrait
import app.plof.game.core.ui.rankOf
import app.plof.game.core.ui.RoundIcon
import app.plof.game.core.ui.RubyPill
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.Wordmark
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch
import java.time.Duration
import java.time.Instant

/** Dove si può andare dalla home. */
interface HomeNav {
    fun practice(lang: String)
    fun daily(lang: String, status: DailyStatus?)
    fun newMatch(mode: String)
    fun matches()
    fun leaderboards()
    fun settings()
    fun shop()
    fun profile()
}

@Composable
fun HomeScreen(api: PlofApi, settings: Settings, dictionaries: DictionaryStore, looks: LookStore, nav: HomeNav) {
    var user by remember { mutableStateOf<UserDto?>(null) }
    var failed by remember { mutableStateOf(false) }
    var attempt by remember { mutableStateOf(0) }
    var lang by remember { mutableStateOf(settings.gameLang) }
    var daily by remember { mutableStateOf<DailyStatus?>(null) }
    var turns by remember { mutableStateOf<Int?>(null) }
    var bonus by remember { mutableStateOf<Long?>(null) }
    val sounds = LocalSounds.current

    LaunchedEffect(Unit) { sounds.music(Music.Menu) }
    LaunchedEffect(attempt) {
        failed = false
        runCatching { api.ensureSession() }.onSuccess { user = it }.onFailure { failed = true }
        val u = user ?: return@LaunchedEffect
        // lingua dell'interfaccia scelta nell'app: il server la usa per le notifiche
        if (settings.uiLang.isNotEmpty() && settings.uiLang != u.uiLang) launch { runCatching { api.setUiLang(settings.uiLang) } }
        launch { runCatching { api.inventory() }.onSuccess { looks.update(it.equipped) } }
        // bonus giornaliero: il server lo dà una volta al giorno, qui basta chiederlo
        runCatching { api.loginReward() }.onSuccess { r ->
            if (r.granted) {
                bonus = r.amount
                user = user?.copy(rubies = r.rubies)
                sounds.play(Sfx.Result)
            }
        }
        launch { runCatching { api.matches("active") }.onSuccess { list -> turns = list.count { it.yourTurn } } }
    }
    LaunchedEffect(user != null, lang) {
        if (user == null) return@LaunchedEffect
        launch { runCatching { api.daily(lang) }.onSuccess { daily = it } }
        // il dizionario della lingua si scarica mentre si è ancora qui: in partita il verdetto è immediato
        dictionaries.get(lang)
    }
    LaunchedEffect(bonus) { if (bonus != null) { delay(3500); bonus = null } }

    FeltBackground {
        Column(
            Modifier.fillMaxSize().systemBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 18.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Header(user, nav::settings, nav::profile)
            Spacer(Modifier.height(14.dp))
            DroppingTitle()
            Wordmark(40.sp)
            AnimatedVisibility(bonus != null, enter = slideInVertically() + fadeIn(), exit = fadeOut()) {
                Text(
                    stringResource(R.string.login_bonus, bonus ?: 0), color = Plof.Gold,
                    style = MaterialTheme.typography.titleMedium, modifier = Modifier.padding(top = 6.dp),
                )
            }
            Spacer(Modifier.height(18.dp))

            if (failed) {
                ErrorRetry("NETWORK") { attempt++ }
                return@Column
            }
            val ready = user != null

            DailyCard(daily, enabled = ready) { nav.daily(lang, daily) }
            Spacer(Modifier.height(12.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                ModeCard(Icons.Rounded.SmartToy, stringResource(R.string.vs_bot), stringResource(R.string.vs_bot_sub), Color(0xFF3E7CB1), ready, Modifier.weight(1f)) { nav.newMatch("bot") }
                ModeCard(Icons.Rounded.Bolt, stringResource(R.string.quick_match), stringResource(R.string.quick_match_sub), Color(0xFFE0782F), ready, Modifier.weight(1f)) { nav.newMatch("random") }
            }
            Spacer(Modifier.height(12.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                ModeCard(Icons.Rounded.Group, stringResource(R.string.vs_friend), stringResource(R.string.vs_friend_sub), Color(0xFF7A5BC7), ready, Modifier.weight(1f)) { nav.newMatch("friend") }
                ModeCard(Icons.Rounded.Diamond, stringResource(R.string.rubies_match), stringResource(R.string.rubies_match_sub), Plof.Ruby, ready, Modifier.weight(1f)) { nav.newMatch("rubies") }
            }
            Spacer(Modifier.height(12.dp))
            val turnsText = when (val t = turns) {
                null, 0 -> stringResource(R.string.no_turns)
                else -> pluralStringResource(R.plurals.your_turn_count, t, t)
            }
            WideCard(Icons.Rounded.SportsEsports, stringResource(R.string.my_matches), turnsText, ready, badge = turns?.takeIf { it > 0 }, onClick = nav::matches)
            Spacer(Modifier.height(10.dp))
            WideCard(Icons.Rounded.EmojiEvents, stringResource(R.string.leaderboards), stringResource(R.string.leaderboards_sub), ready, onClick = nav::leaderboards)
            Spacer(Modifier.height(10.dp))
            Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
                SmallCard(Icons.Rounded.Storefront, stringResource(R.string.shop), ready, Modifier.weight(1f), onClick = nav::shop)
                SmallCard(Icons.Rounded.Person, stringResource(R.string.profile), ready, Modifier.weight(1f), onClick = nav::profile)
            }
            Spacer(Modifier.height(10.dp))
            WideCard(Icons.Rounded.School, stringResource(R.string.practice_short), stringResource(R.string.practice_sub), ready) { nav.practice(lang) }

            Spacer(Modifier.height(22.dp))
            Text(stringResource(R.string.game_lang), style = MaterialTheme.typography.labelLarge, color = Plof.Cream.copy(alpha = 0.8f))
            Spacer(Modifier.height(8.dp))
            Segmented(
                listOf("it" to stringResource(R.string.lang_it), "en" to stringResource(R.string.lang_en)), lang,
                { lang = it; settings.gameLang = it; daily = null }, Modifier.width(260.dp),
            )
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun Header(user: UserDto?, onSettings: () -> Unit, onProfile: () -> Unit) {
    val look = LocalLook.current
    val sounds = LocalSounds.current
    Row(Modifier.fillMaxWidth().padding(top = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        Portrait(
            user?.avatarId ?: look.avatar, 50.dp, frame = look.frame,
            modifier = Modifier.clip(CircleShape).clickable(enabled = user != null) { sounds.play(Sfx.Tap); onProfile() },
        )
        Spacer(Modifier.width(10.dp))
        Column(Modifier.weight(1f).clickable(enabled = user != null) { sounds.play(Sfx.Tap); onProfile() }) {
            Text(
                user?.nickname ?: stringResource(R.string.connecting), color = Plof.Cream, maxLines = 1, overflow = TextOverflow.Ellipsis,
                style = MaterialTheme.typography.titleMedium,
            )
            if (user != null) {
                Text(stringResource(R.string.level_short, user.level), color = Plof.Gold, style = MaterialTheme.typography.labelMedium)
            }
        }
        if (user != null) RubyPill(user.rubies)
        Spacer(Modifier.width(10.dp))
        RoundIcon(Icons.Rounded.Settings, stringResource(R.string.settings), onSettings)
    }
}

/** Effetto pressione condiviso dalle schede: si abbassano sotto il dito. */
@Composable
private fun pressScale(source: MutableInteractionSource): Float {
    val pressed by source.collectIsPressedAsState()
    val s by animateFloatAsState(if (pressed) 0.96f else 1f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessMedium), label = "press")
    return s
}

@Composable
private fun DailyCard(status: DailyStatus?, enabled: Boolean, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    val source = remember { MutableInteractionSource() }
    val sub = when {
        status == null -> " "
        status.played -> status.rank?.let { stringResource(R.string.daily_sub_done, rankOf(it, status.participants), status.score ?: 0) }
            ?: stringResource(R.string.daily_sub_done_norank, status.score ?: 0)
        status.inProgress != null -> stringResource(R.string.daily_sub_resume)
        else -> stringResource(R.string.daily_sub_play, untilText(status.closesAt))
    }
    Row(
        Modifier.fillMaxWidth().scale(pressScale(source)).clip(RoundedCornerShape(24.dp))
            .background(Brush.linearGradient(listOf(Plof.Gold, Color(0xFFF2A541))))
            .clickable(source, indication = null, enabled = enabled) { sounds.play(Sfx.Tap); onClick() }
            .graphicsLayer { alpha = if (enabled) 1f else 0.6f }
            .padding(18.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.size(54.dp).clip(RoundedCornerShape(16.dp)).background(Plof.Ink.copy(alpha = 0.12f)), contentAlignment = Alignment.Center) {
            Icon(Icons.Rounded.CalendarToday, null, tint = Plof.Ink, modifier = Modifier.size(30.dp))
        }
        Spacer(Modifier.width(14.dp))
        Column(Modifier.weight(1f)) {
            Text(stringResource(R.string.daily), fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp, color = Plof.Ink)
            Text(sub, style = MaterialTheme.typography.bodyMedium, color = Plof.Ink.copy(alpha = 0.8f))
            val streak = status?.streak?.current ?: 0
            if (streak > 0) {
                Row(verticalAlignment = Alignment.CenterVertically, modifier = Modifier.padding(top = 4.dp)) {
                    Icon(Icons.Rounded.LocalFireDepartment, null, tint = Plof.RubyDark, modifier = Modifier.size(18.dp))
                    Text(pluralStringResource(R.plurals.streak, streak, streak), style = MaterialTheme.typography.labelMedium, color = Plof.RubyDark)
                }
            }
        }
        Icon(Icons.Rounded.ChevronRight, null, tint = Plof.Ink)
    }
}

@Composable
private fun ModeCard(icon: ImageVector, title: String, sub: String, color: Color, enabled: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    val source = remember { MutableInteractionSource() }
    Column(
        modifier.heightIn(min = 150.dp).scale(pressScale(source)).clip(RoundedCornerShape(22.dp))
            .background(Brush.verticalGradient(listOf(color.copy(alpha = 0.95f), color.copy(alpha = 0.7f))))
            .clickable(source, indication = null, enabled = enabled) { sounds.play(Sfx.Tap); onClick() }
            .graphicsLayer { alpha = if (enabled) 1f else 0.6f }
            .padding(14.dp),
    ) {
        Box(Modifier.size(42.dp).clip(CircleShape).background(Color.White.copy(alpha = 0.2f)), contentAlignment = Alignment.Center) {
            Icon(icon, null, tint = Color.White, modifier = Modifier.size(24.dp))
        }
        Spacer(Modifier.height(10.dp))
        Text(title, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 18.sp, color = Color.White, lineHeight = 20.sp)
        Spacer(Modifier.height(4.dp))
        Text(sub, style = MaterialTheme.typography.bodySmall, color = Color.White.copy(alpha = 0.85f))
    }
}

@Composable
private fun WideCard(icon: ImageVector, title: String, sub: String?, enabled: Boolean, badge: Int? = null, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    val source = remember { MutableInteractionSource() }
    Row(
        Modifier.fillMaxWidth().scale(pressScale(source)).clip(RoundedCornerShape(20.dp)).background(Color.Black.copy(alpha = 0.24f))
            .clickable(source, indication = null, enabled = enabled) { sounds.play(Sfx.Tap); onClick() }
            .graphicsLayer { alpha = if (enabled) 1f else 0.6f }
            .padding(horizontal = 16.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(icon, null, tint = Plof.Gold, modifier = Modifier.size(28.dp))
        Spacer(Modifier.width(14.dp))
        Column(Modifier.weight(1f)) {
            Text(title, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 18.sp, color = Plof.Cream)
            if (sub != null) Text(sub, style = MaterialTheme.typography.bodySmall, color = Plof.Cream.copy(alpha = 0.7f))
        }
        if (badge != null) {
            Box(Modifier.size(26.dp).clip(CircleShape).background(Plof.Ruby), contentAlignment = Alignment.Center) {
                Text("$badge", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 14.sp, color = Color.White)
            }
            Spacer(Modifier.width(8.dp))
        }
        Icon(Icons.Rounded.ChevronRight, null, tint = Plof.Cream.copy(alpha = 0.6f))
    }
}

@Composable
private fun SmallCard(icon: ImageVector, title: String, enabled: Boolean, modifier: Modifier, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    val source = remember { MutableInteractionSource() }
    Row(
        modifier.scale(pressScale(source)).clip(RoundedCornerShape(20.dp)).background(Color.Black.copy(alpha = 0.24f))
            .clickable(source, indication = null, enabled = enabled) { sounds.play(Sfx.Tap); onClick() }
            .graphicsLayer { alpha = if (enabled) 1f else 0.6f }
            .padding(horizontal = 16.dp, vertical = 14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(icon, null, tint = Plof.Gold, modifier = Modifier.size(26.dp))
        Spacer(Modifier.width(10.dp))
        Text(title, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 17.sp, color = Plof.Cream)
    }
}

/** "5 h 20 min" fino all'istante indicato. */
@Composable
fun untilText(iso: String): String {
    val day = stringResource(R.string.day_abbr)
    val d = runCatching { Duration.between(Instant.now(), java.time.OffsetDateTime.parse(iso).toInstant()) }.getOrNull() ?: return ""
    val m = d.toMinutes().coerceAtLeast(0)
    return when {
        m >= 24 * 60 -> "${m / (24 * 60)} $day ${(m / 60) % 24} h"
        m >= 60 -> "${m / 60} h ${m % 60} min"
        else -> "$m min"
    }
}

/** Le lettere di PLOF cadono una dopo l'altra e rimbalzano. */
@Composable
private fun DroppingTitle() {
    val letters = listOf("P", "L", "O", "F")
    Row(horizontalArrangement = Arrangement.spacedBy(8.dp)) {
        letters.forEachIndexed { i, l ->
            val sounds = LocalSounds.current
            val y = remember { Animatable(-600f) }
            val rot = remember { Animatable(if (i % 2 == 0) -14f else 12f) }
            LaunchedEffect(Unit) {
                delay(120L * i + 150)
                launch {
                    var landed = false
                    y.animateTo(0f, spring(dampingRatio = 0.45f, stiffness = 380f)) {
                        if (!landed && value >= -1f) { landed = true; sounds.play(Sfx.Drop, 0.8f, 1.1f - 0.07f * i) }
                    }
                }
                rot.animateTo(if (i % 2 == 0) -4f else 4f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessLow))
            }
            Box(Modifier.graphicsLayer { translationY = y.value; rotationZ = rot.value }) {
                Tile(l, null, 50.dp)
            }
        }
    }
}
