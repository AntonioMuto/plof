package app.plof.game.core.ui

import androidx.compose.animation.animateColorAsState
import androidx.compose.foundation.background
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ColumnScope
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.RowScope
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.automirrored.rounded.ArrowBack
import androidx.compose.material.icons.rounded.Diamond
import androidx.compose.material3.CircularProgressIndicator
import androidx.compose.material3.Icon
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof

/** Schermata secondaria: feltro, freccia per tornare indietro, titolo e contenuto. */
@Composable
fun PlofScreen(
    title: String,
    onBack: () -> Unit,
    actions: @Composable RowScope.() -> Unit = {},
    content: @Composable ColumnScope.() -> Unit,
) {
    FeltBackground {
        Column(Modifier.fillMaxSize().systemBarsPadding().padding(horizontal = 18.dp)) {
            Row(Modifier.fillMaxWidth().padding(top = 8.dp, bottom = 12.dp), verticalAlignment = Alignment.CenterVertically) {
                RoundIcon(Icons.AutoMirrored.Rounded.ArrowBack, stringResource(R.string.back), onBack)
                Spacer(Modifier.width(14.dp))
                Text(title, style = MaterialTheme.typography.headlineSmall, color = Plof.Cream, modifier = Modifier.weight(1f))
                actions()
            }
            content()
        }
    }
}

/** Pulsante tondo e scuro con un'icona. */
@Composable
fun RoundIcon(icon: ImageVector, label: String, onClick: () -> Unit, size: Dp = 44.dp, tint: Color = Plof.Cream) {
    val sounds = LocalSounds.current
    Box(
        Modifier.size(size).clip(CircleShape).background(Color.Black.copy(alpha = 0.25f))
            .clickable { sounds.play(Sfx.Tap); onClick() },
        contentAlignment = Alignment.Center,
    ) { Icon(icon, label, tint = tint, modifier = Modifier.size(size * 0.55f)) }
}

/** Riquadro scuro e arrotondato. */
@Composable
fun Panel(modifier: Modifier = Modifier, padding: Dp = 16.dp, content: @Composable ColumnScope.() -> Unit) {
    Column(
        modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(Color.Black.copy(alpha = 0.22f)).padding(padding),
        content = content,
    )
}

/** Selettore a pillole (lingua, schede, ambito). */
@Composable
fun Segmented(options: List<Pair<String, String>>, selected: String, onChange: (String) -> Unit, modifier: Modifier = Modifier) {
    val sounds = LocalSounds.current
    Row(modifier.clip(RoundedCornerShape(18.dp)).background(Color.Black.copy(alpha = 0.25f)).padding(4.dp)) {
        for ((code, label) in options) {
            val on = selected == code
            val bg by animateColorAsState(if (on) Plof.Gold else Color.Transparent, label = "seg")
            Box(
                Modifier.weight(1f).clip(RoundedCornerShape(14.dp)).background(bg)
                    .clickable { if (!on) { sounds.play(Sfx.Tap); onChange(code) } }
                    .padding(horizontal = 6.dp, vertical = 10.dp),
                contentAlignment = Alignment.Center,
            ) {
                Text(label, style = MaterialTheme.typography.labelLarge, color = if (on) Plof.Ink else Plof.Cream, textAlign = TextAlign.Center, maxLines = 1, softWrap = false)
            }
        }
    }
}

/** Saldo in rubini. */
@Composable
fun RubyPill(amount: Long, modifier: Modifier = Modifier) {
    Row(
        modifier.clip(RoundedCornerShape(50)).background(Color.Black.copy(alpha = 0.28f)).padding(horizontal = 12.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Icon(Icons.Rounded.Diamond, null, tint = Plof.Ruby, modifier = Modifier.size(18.dp))
        Spacer(Modifier.width(6.dp))
        Text("$amount", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 17.sp, color = Plof.Cream)
    }
}

@Composable
fun Loading(modifier: Modifier = Modifier) {
    Box(modifier.fillMaxWidth().padding(32.dp), contentAlignment = Alignment.Center) {
        CircularProgressIndicator(color = Plof.Gold, strokeWidth = 3.dp, modifier = Modifier.size(36.dp))
    }
}

/** Errore con il tasto per riprovare; i codici noti hanno un testo tradotto. */
@Composable
fun ErrorRetry(code: String?, onRetry: () -> Unit) {
    Column(Modifier.fillMaxWidth().padding(24.dp), horizontalAlignment = Alignment.CenterHorizontally) {
        Text(errorText(code), color = Plof.Cream, style = MaterialTheme.typography.bodyLarge, textAlign = TextAlign.Center)
        Spacer(Modifier.height(12.dp))
        PlofButton(stringResource(R.string.retry), onRetry, color = Plof.Gold, edge = Plof.GoldDark, textColor = Plof.Ink)
    }
}

@Composable
fun errorText(code: String?): String = when (code) {
    "NETWORK", null -> stringResource(R.string.error_network)
    "RUBIES_INSUFFICIENT" -> stringResource(R.string.error_rubies)
    "RUBIES_NOT_ELIGIBLE" -> stringResource(R.string.error_rubies_eligible)
    "OPPONENT_NOT_FOUND", "OPPONENT_INVALID" -> stringResource(R.string.error_user_not_found)
    "TOO_MANY_MATCHES" -> stringResource(R.string.error_too_many)
    "NOT_YOUR_TURN", "ROUND_ALREADY_PLAYED" -> stringResource(R.string.error_not_your_turn)
    "MATCH_CLOSED" -> stringResource(R.string.error_match_closed)
    "NICKNAME_INVALID" -> stringResource(R.string.error_nickname)
    "NICKNAME_TAKEN" -> stringResource(R.string.error_nickname_taken)
    "BOT_LOCKED" -> stringResource(R.string.error_bot_locked)
    "RATE_LIMITED" -> stringResource(R.string.error_rate)
    else -> stringResource(R.string.error_generic, code)
}

/** Codice d'errore da un'eccezione delle API. */
fun Throwable.code(): String = (this as? app.plof.game.core.network.ApiException)?.code ?: "NETWORK"

@Composable
fun SectionTitle(text: String, modifier: Modifier = Modifier) {
    Text(text, style = MaterialTheme.typography.titleMedium, color = Plof.Cream.copy(alpha = 0.85f), modifier = modifier.padding(vertical = 8.dp))
}

/** Spazio orizzontale tra elementi in riga. */
val RowGap = Arrangement.spacedBy(10.dp)
