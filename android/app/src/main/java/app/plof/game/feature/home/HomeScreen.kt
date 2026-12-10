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
import app.plof.game.core.data.Settings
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
fun HomeScreen(api: PlofApi, settings: Settings, onPractice: (lang: String) -> Unit) {
    var user by remember { mutableStateOf<UserDto?>(null) }
    var failed by remember { mutableStateOf(false) }
    var attempt by remember { mutableStateOf(0) }
    var lang by remember { mutableStateOf(settings.gameLang) }
    val scope = rememberCoroutineScope()

    LaunchedEffect(attempt) {
        failed = false
        runCatching { api.ensureSession() }.onSuccess { user = it }.onFailure { failed = true }
    }

    FeltBackground {
        Column(
            Modifier.fillMaxSize().systemBarsPadding().verticalScroll(rememberScrollState()).padding(horizontal = 24.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            Spacer(Modifier.height(40.dp))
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
            val y = remember { Animatable(-600f) }
            val rot = remember { Animatable(if (i % 2 == 0) -14f else 12f) }
            LaunchedEffect(Unit) {
                delay(120L * i + 150)
                launch { y.animateTo(0f, spring(dampingRatio = 0.45f, stiffness = 380f)) }
                rot.animateTo(if (i % 2 == 0) -4f else 4f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessLow))
            }
            Box(Modifier.graphicsLayer { translationY = y.value; rotationZ = rot.value }) {
                Tile(l, null, 62.dp)
            }
        }
    }
}

@Composable
private fun LangSwitch(lang: String, onChange: (String) -> Unit) {
    Row(
        Modifier.clip(RoundedCornerShape(18.dp)).background(Color.Black.copy(alpha = 0.25f)).padding(4.dp),
    ) {
        for ((code, label) in listOf("it" to R.string.lang_it, "en" to R.string.lang_en)) {
            val bg by animateColorAsState(if (lang == code) Plof.Gold else Color.Transparent, label = "lang")
            Box(
                Modifier.clip(RoundedCornerShape(14.dp)).background(bg).clickable { onChange(code) }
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
