package app.plof.game.feature.settings

import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.text.KeyboardOptions
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.MusicNote
import androidx.compose.material.icons.rounded.Vibration
import androidx.compose.material.icons.automirrored.rounded.VolumeUp
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.OutlinedTextField
import androidx.compose.material3.OutlinedTextFieldDefaults
import androidx.compose.material3.Slider
import androidx.compose.material3.SliderDefaults
import androidx.compose.material3.Switch
import androidx.compose.material3.SwitchDefaults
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
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.input.KeyboardType
import androidx.compose.ui.unit.dp
import app.plof.game.BuildConfig
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.data.Settings
import app.plof.game.core.network.PlofApi
import app.plof.game.core.ui.Panel
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.PlofScreen
import app.plof.game.core.ui.SectionTitle
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.code
import app.plof.game.core.ui.errorText
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.launch

@Composable
fun SettingsScreen(api: PlofApi, settings: Settings, onBack: () -> Unit, onServerChanged: () -> Unit, onUiLangChanged: () -> Unit) {
    val sounds = LocalSounds.current
    val scope = rememberCoroutineScope()
    var vibration by remember { mutableStateOf(settings.vibration) }
    var lang by remember { mutableStateOf(settings.gameLang) }
    var nickname by remember { mutableStateOf("") }
    var nickMsg by remember { mutableStateOf<String?>(null) }
    var nickError by remember { mutableStateOf<String?>(null) }
    LaunchedEffect(Unit) { runCatching { api.me() }.onSuccess { nickname = it.nickname } }

    PlofScreen(stringResource(R.string.settings), onBack) {
        Column(Modifier.verticalScroll(rememberScrollState())) {
            SectionTitle(stringResource(R.string.audio))
            Panel {
                VolumeRow(Icons.Rounded.MusicNote, stringResource(R.string.music_volume), sounds.musicVolume, sounds::setMusic) {}
                Spacer(Modifier.height(6.dp))
                // l'anteprima suona al rilascio del cursore, non a ogni passo
                VolumeRow(Icons.AutoMirrored.Rounded.VolumeUp, stringResource(R.string.sfx_volume), sounds.sfxVolume, sounds::setSfx) { sounds.play(Sfx.Valid) }
                Spacer(Modifier.height(6.dp))
                Row(verticalAlignment = Alignment.CenterVertically) {
                    Icon(Icons.Rounded.Vibration, null, tint = Plof.Gold, modifier = Modifier.size(24.dp))
                    Spacer(Modifier.width(12.dp))
                    Text(stringResource(R.string.vibration), color = Plof.Cream, style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f))
                    Switch(
                        vibration, { vibration = it; settings.vibration = it; sounds.play(Sfx.Tap) },
                        colors = SwitchDefaults.colors(checkedTrackColor = Plof.Gold, checkedThumbColor = Plof.Ink),
                    )
                }
            }

            SectionTitle(stringResource(R.string.profile))
            Panel {
                Text(stringResource(R.string.nickname), color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.labelLarge)
                Spacer(Modifier.height(6.dp))
                OutlinedTextField(
                    nickname, { nickname = it.take(16); nickMsg = null; nickError = null }, singleLine = true,
                    placeholder = { Text(stringResource(R.string.nickname_hint)) },
                    colors = fieldColors(), modifier = Modifier.fillMaxWidth(),
                    supportingText = {
                        nickError?.let { Text(it, color = Plof.Invalid) } ?: nickMsg?.let { Text(it, color = Plof.Valid) }
                    },
                )
                val savedText = stringResource(R.string.saved)
                val errNick = errorText("NICKNAME_INVALID")
                val errTaken = errorText("NICKNAME_TAKEN")
                val errNet = errorText("NETWORK")
                PlofButton(stringResource(R.string.save), {
                    scope.launch {
                        runCatching { api.setNickname(nickname.trim()) }
                            .onSuccess { nickname = it.nickname; nickMsg = savedText }
                            .onFailure { e ->
                                nickError = when (e.code()) {
                                    "NICKNAME_INVALID" -> errNick
                                    "NICKNAME_TAKEN" -> errTaken
                                    else -> errNet
                                }
                            }
                    }
                }, color = Plof.Gold, edge = Plof.GoldDark, textColor = Plof.Ink)
            }

            SectionTitle(stringResource(R.string.app_lang))
            Segmented(
                listOf("" to stringResource(R.string.lang_system), "it" to stringResource(R.string.lang_it), "en" to stringResource(R.string.lang_en)),
                settings.uiLang,
                { l ->
                    if (l != settings.uiLang) {
                        // l'interfaccia cambia subito; il server la riceve al ritorno nella home
                        settings.uiLang = l
                        onUiLangChanged()
                    }
                },
            )
            Text(
                stringResource(R.string.app_lang_hint), color = Plof.Cream.copy(alpha = 0.6f),
                style = MaterialTheme.typography.bodySmall, modifier = Modifier.padding(top = 6.dp),
            )

            SectionTitle(stringResource(R.string.game_lang))
            Segmented(
                listOf("it" to stringResource(R.string.lang_it), "en" to stringResource(R.string.lang_en)), lang,
                { lang = it; settings.gameLang = it },
            )

            if (BuildConfig.DEBUG) {
                SectionTitle(stringResource(R.string.server))
                Panel { ServerBox(settings, onServerChanged) }
            }

            SectionTitle(stringResource(R.string.about))
            Panel {
                Text(stringResource(R.string.version, BuildConfig.VERSION_NAME), color = Plof.Cream, style = MaterialTheme.typography.bodyLarge)
                Spacer(Modifier.height(6.dp))
                Text(stringResource(R.string.credits), color = Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.bodySmall)
            }
            Spacer(Modifier.height(24.dp))
        }
    }
}

@Composable
private fun VolumeRow(icon: ImageVector, label: String, value: Float, onChange: (Float) -> Unit, onDone: () -> Unit) {
    Row(verticalAlignment = Alignment.CenterVertically) {
        Icon(icon, null, tint = Plof.Gold, modifier = Modifier.size(24.dp))
        Spacer(Modifier.width(12.dp))
        Text(label, color = Plof.Cream, style = MaterialTheme.typography.bodyLarge, modifier = Modifier.weight(1f))
        Text(
            if (value <= 0f) stringResource(R.string.off) else "${(value * 100).toInt()}%",
            color = Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.labelMedium,
        )
    }
    Slider(
        value, onChange, onValueChangeFinished = onDone,
        colors = SliderDefaults.colors(thumbColor = Plof.Gold, activeTrackColor = Plof.Gold, inactiveTrackColor = Plof.Cream.copy(alpha = 0.2f)),
    )
}

@Composable
private fun fieldColors() = OutlinedTextFieldDefaults.colors(
    focusedTextColor = Plof.Cream, unfocusedTextColor = Plof.Cream, cursorColor = Plof.Gold,
    focusedBorderColor = Plof.Gold, unfocusedBorderColor = Plof.Cream.copy(alpha = 0.4f),
    focusedPlaceholderColor = Plof.Cream.copy(alpha = 0.4f), unfocusedPlaceholderColor = Plof.Cream.copy(alpha = 0.4f),
)

/** Solo nelle build di prova: indirizzo del server (PC di casa o VPS). */
@Composable
private fun ServerBox(settings: Settings, onSaved: () -> Unit) {
    var url by remember { mutableStateOf(settings.apiUrl) }
    Column(Modifier.fillMaxWidth()) {
        OutlinedTextField(
            url, { url = it }, singleLine = true,
            placeholder = { Text(stringResource(R.string.server_hint)) },
            keyboardOptions = KeyboardOptions(keyboardType = KeyboardType.Uri),
            colors = fieldColors(), modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(8.dp))
        PlofButton(stringResource(R.string.save), {
            if (url.trim().trimEnd('/') != settings.apiUrl) {
                settings.apiUrl = url
                settings.clearSession()
                onSaved()
            }
        }, color = Plof.FeltLight, edge = Plof.FeltDeep)
    }
}
