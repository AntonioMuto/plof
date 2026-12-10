package app.plof.game.feature.home

import androidx.compose.animation.AnimatedVisibility
import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.BuildConfig
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Music
import app.plof.game.core.audio.Sfx
import app.plof.game.core.data.DictionaryStore
import app.plof.game.core.data.Settings
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.drawscope.DrawScope
import androidx.compose.ui.graphics.drawscope.Stroke
import app.plof.game.core.network.PlofApi
import app.plof.game.core.network.UserDto
import app.plof.game.core.ui.FeltBackground
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.Wordmark
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.delay
import kotlinx.coroutines.launch

@Composable
fun HomeScreen(api: PlofApi, settings: Settings, dictionaries: DictionaryStore, onPractice: (lang: String) -> Unit) {
    var user by remember { mutableStateOf<UserDto?>(null) }
    var failed by remember { mutableStateOf(false) }
    var attempt by remember { mutableStateOf(0) }
    var lang by remember { mutableStateOf(settings.gameLang) }
    val scope = rememberCoroutineScope()
    val sounds = LocalSounds.current

    LaunchedEffect(Unit) { sounds.music(Music.Menu) }
    // il dizionario della lingua si scarica mentre si è ancora qui: in partita il verdetto è immediato
    LaunchedEffect(user != null, lang) { if (user != null) dictionaries.get(lang) }

    LaunchedEffect(attempt) {
        failed = false
        runCatching { api.ensureSession() }.onSuccess { user = it }.onFailure { failed = true }
    }

    FeltBackground {
        Column(
            Modifier.fillMaxSize().systemBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Row(Modifier.fillMaxWidth().padding(top = 8.dp), horizontalArrangement = Arrangement.End) {
                RoundToggle(sounds.musicOn, sounds::toggleMusic) { on -> drawNote(on) }
                Spacer(Modifier.size(10.dp))
                RoundToggle(sounds.soundOn, sounds::toggleSound) { on -> drawSpeaker(on) }
            }
            Spacer(Modifier.height(8.dp))
            DroppingTitle()
            Spacer(Modifier.height(6.dp))
            Wordmark(56.sp)
            Text(stringResource(R.string.tagline), style = MaterialTheme.typography.bodyLarge, color = Plof.Cream.copy(alpha = 0.8f))
            Spacer(Modifier.height(36.dp))

            Box(Modifier.height(28.dp), contentAlignment = Alignment.Center) {
                when {
                    user != null -> Text(stringResource(R.string.hello, user!!.nickname), style = MaterialTheme.typography.titleMedium, color = Plof.Cream)
                    failed -> Text(
                        stringResource(R.string.error_network), style = MaterialTheme.typography.bodyMedium,
                        color = Plof.Invalid, modifier = Modifier.clickable { attempt++ },
                    )
                    else -> Text(stringResource(R.string.connecting), style = MaterialTheme.typography.bodyMedium, color = Plof.Cream.copy(alpha = 0.7f))
                }
            }
            Spacer(Modifier.height(20.dp))
            PlofButton(
                stringResource(R.string.practice), { onPractice(lang) },
                subtitle = stringResource(R.string.practice_sub), enabled = user != null,
            )
            if (failed) {
                Spacer(Modifier.height(12.dp))
                PlofButton(stringResource(R.string.retry), { attempt++ }, color = Plof.Gold, edge = Plof.GoldDark, textColor = Plof.Ink)
            }
            Spacer(Modifier.height(28.dp))
            Text(stringResource(R.string.game_lang), style = MaterialTheme.typography.labelLarge, color = Plof.Cream.copy(alpha = 0.8f))
            Spacer(Modifier.height(8.dp))
            LangSwitch(lang) { lang = it; settings.gameLang = it }

            if (BuildConfig.DEBUG) {
                Spacer(Modifier.height(36.dp))
                ServerBox(settings) { scope.launch { user = null; attempt++ } }
            }
            Spacer(Modifier.height(24.dp))
        }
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
                Tile(l, null, 62.dp)
            }
        }
    }
}

/** Pulsante tondo con icona disegnata: barrata quando è spento. */
@Composable
private fun RoundToggle(on: Boolean, onClick: () -> Unit, icon: DrawScope.(Boolean) -> Unit) {
    Box(
        Modifier.size(44.dp).clip(CircleShape).background(Color.Black.copy(alpha = 0.25f)).clickable(onClick = onClick),
        contentAlignment = Alignment.Center,
    ) {
        Canvas(Modifier.size(22.dp)) {
            icon(on)
            if (!on) {
                drawLine(Plof.Invalid, Offset(size.width * 0.08f, size.height * 0.08f), Offset(size.width * 0.92f, size.height * 0.92f), 2.6.dp.toPx(), StrokeCap.Round)
            }
        }
    }
}

private fun DrawScope.drawSpeaker(on: Boolean) {
    val w = size.width
    val h = size.height
    val c = if (on) Plof.Cream else Plof.Cream.copy(alpha = 0.5f)
    val body = Path().apply {
        moveTo(w * 0.08f, h * 0.36f); lineTo(w * 0.3f, h * 0.36f); lineTo(w * 0.55f, h * 0.12f)
        lineTo(w * 0.55f, h * 0.88f); lineTo(w * 0.3f, h * 0.64f); lineTo(w * 0.08f, h * 0.64f); close()
    }
    drawPath(body, c)
    if (on) {
        val st = Stroke(2.dp.toPx(), cap = StrokeCap.Round)
        drawArc(c, -50f, 100f, false, Offset(w * 0.42f, h * 0.3f), Size(w * 0.36f, h * 0.4f), style = st)
        drawArc(c, -55f, 110f, false, Offset(w * 0.4f, h * 0.12f), Size(w * 0.56f, h * 0.76f), style = st)
    }
}

private fun DrawScope.drawNote(on: Boolean) {
    val w = size.width
    val h = size.height
    val c = if (on) Plof.Cream else Plof.Cream.copy(alpha = 0.5f)
    val stroke = 2.2.dp.toPx()
    drawCircle(c, w * 0.15f, Offset(w * 0.25f, h * 0.78f))
    drawCircle(c, w * 0.15f, Offset(w * 0.75f, h * 0.68f))
    drawLine(c, Offset(w * 0.38f, h * 0.78f), Offset(w * 0.38f, h * 0.18f), stroke)
    drawLine(c, Offset(w * 0.88f, h * 0.68f), Offset(w * 0.88f, h * 0.08f), stroke)
    drawLine(c, Offset(w * 0.38f, h * 0.18f), Offset(w * 0.88f, h * 0.08f), stroke * 1.8f)
}

@Composable
private fun LangSwitch(lang: String, onChange: (String) -> Unit) {
    val sounds = LocalSounds.current
    Row(
        Modifier.clip(RoundedCornerShape(18.dp)).background(Color.Black.copy(alpha = 0.25f)).padding(4.dp),
    ) {
        for ((code, label) in listOf("it" to R.string.lang_it, "en" to R.string.lang_en)) {
            val bg by animateColorAsState(if (lang == code) Plof.Gold else Color.Transparent, label = "lang")
            Box(
                Modifier.clip(RoundedCornerShape(14.dp)).background(bg).clickable { sounds.play(Sfx.Tap); onChange(code) }
                    .padding(horizontal = 22.dp, vertical = 10.dp),
            ) {
                Text(stringResource(label), style = MaterialTheme.typography.labelLarge, color = if (lang == code) Plof.Ink else Plof.Cream)
            }
        }
    }
}

/** Solo nelle build di prova: indirizzo del server (PC di casa o VPS). */
@Composable
private fun ServerBox(settings: Settings, onSaved: () -> Unit) {
    var open by remember { mutableStateOf(false) }
    var url by remember { mutableStateOf(settings.apiUrl) }
    Column(horizontalAlignment = Alignment.CenterHorizontally, modifier = Modifier.fillMaxWidth()) {
        Text(
            "⚙ " + stringResource(R.string.server) + ": " + settings.apiUrl,
            style = MaterialTheme.typography.labelMedium, color = Plof.Cream.copy(alpha = 0.6f),
            modifier = Modifier.clickable { open = !open }.padding(8.dp),
        )
        AnimatedVisibility(open) {
            Column(horizontalAlignment = Alignment.CenterHorizontally) {
                OutlinedTextField(
                    url, { url = it }, singleLine = true,
                    placeholder = { Text(stringResource(R.string.server_hint)) },
                    keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
                    colors = OutlinedTextFieldDefaults.colors(
                        focusedTextColor = Plof.Cream, unfocusedTextColor = Plof.Cream,
                        focusedBorderColor = Plof.Gold, unfocusedBorderColor = Plof.Cream.copy(alpha = 0.4f),
                    ),
                    modifier = Modifier.fillMaxWidth(),
                )
                Spacer(Modifier.height(8.dp))
                PlofButton(stringResource(R.string.save), {
                    settings.apiUrl = url
                    settings.clearSession()
                    open = false
                    onSaved()
                }, color = Plof.Gold, edge = Plof.GoldDark, textColor = Plof.Ink)
            }
        }
    }
}
