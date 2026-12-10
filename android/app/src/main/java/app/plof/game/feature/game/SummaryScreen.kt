package app.plof.game.feature.game

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.remember
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.network.FoundWord
import app.plof.game.core.network.RoundResult
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.launch

@Composable
fun SummaryScreen(result: RoundResult, values: Map<String, Int>, onAgain: () -> Unit, onHome: () -> Unit) {
    val count = remember { Animatable(0f) }
    val pop = remember { Animatable(0.3f) }
    val sounds = LocalSounds.current
    LaunchedEffect(result) {
        sounds.play(Sfx.Result)
        launch { pop.animateTo(1f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessLow)) }
        count.animateTo(result.score.toFloat(), tween(1100, easing = FastOutSlowInEasing))
    }
    Column(
        Modifier.fillMaxSize().systemBarsPadding().verticalScroll(rememberScrollState()).padding(22.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(18.dp))
        Text(stringResource(R.string.round_over), style = MaterialTheme.typography.headlineMedium, color = Plof.Cream)
        Spacer(Modifier.height(18.dp))
        Text(stringResource(R.string.your_score), style = MaterialTheme.typography.labelLarge, color = Plof.Cream.copy(alpha = 0.75f))
        Text(
            count.value.toInt().toString(),
            fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 96.sp, color = Plof.Gold,
            modifier = Modifier.graphicsLayer { scaleX = pop.value; scaleY = pop.value },
        )
        Text(
            stringResource(R.string.found_of, result.words.size, result.possibleWords),
            style = MaterialTheme.typography.bodyLarge, color = Plof.Cream,
        )
        Text(
            stringResource(R.string.possible_points, result.possiblePoints),
            style = MaterialTheme.typography.bodyMedium, color = Plof.Cream.copy(alpha = 0.7f),
        )
        Spacer(Modifier.height(24.dp))
        Section(stringResource(R.string.your_words)) {
            if (result.words.isEmpty()) {
                Text(stringResource(R.string.no_words), color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.bodyMedium)
            } else {
                Chips(result.words.sortedByDescending { it.points }, Plof.Valid)
            }
        }
        if (result.missed.isNotEmpty()) {
            Spacer(Modifier.height(16.dp))
            Section(stringResource(R.string.missed)) { Chips(result.missed.take(10), Plof.Gold) }
        }
        Spacer(Modifier.height(28.dp))
        PlofButton(stringResource(R.string.play_again), onAgain)
        Spacer(Modifier.height(14.dp))
        PlofButton(stringResource(R.string.home), onHome, color = Plof.FeltLight, edge = Plof.FeltDeep)
        Spacer(Modifier.height(12.dp))
    }
}

@Composable
private fun Section(title: String, content: @Composable () -> Unit) {
    Column(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(Color.Black.copy(alpha = 0.22f)).padding(16.dp),
    ) {
        Text(title, style = MaterialTheme.typography.titleMedium, color = Plof.Cream)
        Spacer(Modifier.height(10.dp))
        content()
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Chips(words: List<FoundWord>, accent: Color) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        for (w in words) {
            Row(
                Modifier.clip(RoundedCornerShape(12.dp)).background(Plof.Cream).padding(horizontal = 12.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(w.word, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 16.sp, color = Plof.Ink)
                Spacer(Modifier.width(6.dp))
                Text("${w.points}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 14.sp, color = accent.darker())
            }
        }
    }
}

private fun Color.darker() = Color(red * 0.62f, green * 0.62f, blue * 0.62f, alpha)
