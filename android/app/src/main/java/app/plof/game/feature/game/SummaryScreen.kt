package app.plof.game.feature.game

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.FastOutSlowInEasing
import androidx.compose.animation.core.LinearEasing
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.ExperimentalLayoutApi
import androidx.compose.foundation.layout.FlowRow
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableIntStateOf
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.layout.onGloballyPositioned
import androidx.compose.ui.layout.positionInParent
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.game.Board
import app.plof.game.core.network.FoundWord
import app.plof.game.core.network.RoundResult
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.launch

@Composable
fun SummaryScreen(
    result: RoundResult,
    values: Map<String, Int>,
    primary: String,
    onPrimary: () -> Unit,
    onHome: () -> Unit,
) {
    val count = remember { Animatable(0f) }
    val pop = remember { Animatable(0.3f) }
    val sounds = LocalSounds.current
    LaunchedEffect(result) {
        sounds.play(Sfx.Result)
        launch { pop.animateTo(1f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessLow)) }
        count.animateTo(result.score.toFloat(), tween(1100, easing = FastOutSlowInEasing))
    }
    val mine = remember(result) { result.words.sortedByDescending { it.points } }
    val missed = remember(result) { result.missed.take(10) }
    // parola mostrata sulla griglia: all'inizio la migliore trovata, altrimenti la migliore sfuggita
    var shown by remember(result) { mutableStateOf(mine.firstOrNull() ?: missed.firstOrNull()) }
    val scroll = rememberScrollState()
    val scope = rememberCoroutineScope()
    var boardTop by remember { mutableIntStateOf(0) }
    // scegliere una parola in fondo alla lista riporta su la griglia, così il percorso si vede
    val pick: (FoundWord) -> Unit = { w ->
        shown = w
        sounds.play(Sfx.Tap)
        if (scroll.value > boardTop) scope.launch { scroll.animateScrollTo(boardTop) }
    }

    Column(
        Modifier.fillMaxSize().systemBarsPadding().verticalScroll(scroll).padding(22.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(10.dp))
        Text(stringResource(R.string.round_over), style = MaterialTheme.typography.headlineMedium, color = Plof.Cream)
        Spacer(Modifier.height(10.dp))
        Text(stringResource(R.string.your_score), style = MaterialTheme.typography.labelLarge, color = Plof.Cream.copy(alpha = 0.75f))
        Text(
            count.value.toInt().toString(),
            fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 88.sp, color = Plof.Gold,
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
        Spacer(Modifier.height(20.dp))

        val w = shown
        if (result.grid.size == Board.CELLS && w != null) {
            Section(null, Modifier.onGloballyPositioned { boardTop = it.positionInParent().y.toInt() }) {
                val isMine = mine.any { it.word == w.word }
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Text(w.word, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 26.sp, color = if (isMine) Plof.Valid else Plof.Gold)
                    Spacer(Modifier.weight(1f))
                    Text("+${w.points}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp, color = Plof.Cream)
                }
                Text(stringResource(R.string.tap_word_hint), style = MaterialTheme.typography.labelMedium, color = Plof.Cream.copy(alpha = 0.65f))
                Spacer(Modifier.height(10.dp))
                PathBoard(result.grid, values, w.path, if (isMine) Plof.Valid else Plof.Gold)
            }
            Spacer(Modifier.height(16.dp))
        }

        Section(stringResource(R.string.your_words)) {
            if (mine.isEmpty()) {
                Text(stringResource(R.string.no_words), color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.bodyMedium)
            } else {
                Chips(mine, Plof.Valid, shown, pick)
            }
        }
        if (missed.isNotEmpty()) {
            Spacer(Modifier.height(16.dp))
            Section(stringResource(R.string.missed)) { Chips(missed, Plof.Gold, shown, pick) }
        }
        Spacer(Modifier.height(28.dp))
        PlofButton(primary, onPrimary)
        Spacer(Modifier.height(14.dp))
        PlofButton(stringResource(R.string.home), onHome, color = Plof.FeltLight, edge = Plof.FeltDeep)
        Spacer(Modifier.height(12.dp))
    }
}

/** Griglia del round con il percorso della parola che si disegna lettera per lettera. */
@Composable
fun PathBoard(grid: List<String>, values: Map<String, Int>, path: List<Int>, color: Color) {
    val progress = remember { Animatable(0f) }
    LaunchedEffect(path) {
        progress.snapTo(0f)
        progress.animateTo(path.size.toFloat(), tween(110 * path.size.coerceAtLeast(1), easing = LinearEasing))
    }
    BoxWithConstraints(
        Modifier.fillMaxWidth().aspectRatio(1f).clip(RoundedCornerShape(18.dp)).background(Plof.FeltDeep).padding(8.dp),
    ) {
        val density = LocalDensity.current
        val gap = 5.dp
        val cell = (maxWidth - gap * (Board.SIZE - 1)) / Board.SIZE
        val cellPx = with(density) { cell.toPx() }
        val stepPx = with(density) { (cell + gap).toPx() }
        fun center(i: Int) = Offset(Board.col(i) * stepPx + cellPx / 2, Board.row(i) * stepPx + cellPx / 2)
        val reached = progress.value
        for (i in 0 until Board.CELLS) {
            if (grid[i].isEmpty()) continue
            val k = path.indexOf(i)
            val lit = k >= 0 && k < reached
            Box(
                Modifier.offset { IntOffset((Board.col(i) * stepPx).toInt(), (Board.row(i) * stepPx).toInt()) }
                    // le lettere fuori dalla parola si spengono, così il percorso salta all'occhio
                    .graphicsLayer { alpha = if (k >= 0 || path.isEmpty()) 1f else 0.32f },
            ) {
                Tile(grid[i], values[grid[i]], cell, glow = if (lit) color else null)
            }
        }
        Canvas(Modifier.fillMaxSize()) {
            if (path.isEmpty()) return@Canvas
            val p = Path()
            val whole = reached.toInt().coerceAtMost(path.size - 1)
            p.moveTo(center(path[0]).x, center(path[0]).y)
            for (k in 1..whole) p.lineTo(center(path[k]).x, center(path[k]).y)
            // segmento in corso
            if (whole < path.size - 1) {
                val a = center(path[whole])
                val b = center(path[whole + 1])
                val f = reached - whole
                p.lineTo(a.x + (b.x - a.x) * f, a.y + (b.y - a.y) * f)
            }
            // linea sottile e trasparente: collega le lettere senza coprirle
            val sw = cellPx * 0.06f
            drawPath(p, color.copy(alpha = 0.22f), style = Stroke(sw * 2.6f, cap = StrokeCap.Round, join = StrokeJoin.Round))
            drawPath(p, color.copy(alpha = 0.6f), style = Stroke(sw, cap = StrokeCap.Round, join = StrokeJoin.Round))
        }
        // numero d'ordine nell'angolo di ogni lettera già raggiunta
        val badge = cell * 0.3f
        for ((k, i) in path.withIndex()) {
            if (k >= reached) break
            Box(
                Modifier.offset { IntOffset((Board.col(i) * stepPx + cellPx * 0.04f).toInt(), (Board.row(i) * stepPx + cellPx * 0.04f).toInt()) }
                    .size(badge).clip(CircleShape).background(color),
                contentAlignment = Alignment.Center,
            ) {
                Text("${k + 1}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = with(density) { (badge * 0.6f).toSp() }, color = Plof.Ink)
            }
        }
    }
}

@Composable
private fun Section(title: String?, modifier: Modifier = Modifier, content: @Composable () -> Unit) {
    Column(
        modifier.fillMaxWidth().clip(RoundedCornerShape(20.dp)).background(Color.Black.copy(alpha = 0.22f)).padding(16.dp),
    ) {
        if (title != null) {
            Text(title, style = MaterialTheme.typography.titleMedium, color = Plof.Cream)
            Spacer(Modifier.height(10.dp))
        }
        content()
    }
}

@OptIn(ExperimentalLayoutApi::class)
@Composable
private fun Chips(words: List<FoundWord>, accent: Color, selected: FoundWord?, onPick: (FoundWord) -> Unit) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        for (w in words) {
            val sel = selected?.word == w.word
            Row(
                Modifier.clip(RoundedCornerShape(12.dp))
                    .background(if (sel) accent else Plof.Cream)
                    .border(2.dp, if (sel) Color.White.copy(alpha = 0.7f) else Color.Transparent, RoundedCornerShape(12.dp))
                    .clickable(enabled = w.path.isNotEmpty()) { onPick(w) }
                    .padding(horizontal = 12.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(w.word, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 16.sp, color = Plof.Ink)
                Spacer(Modifier.width(6.dp))
                Text("${w.points}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 14.sp, color = if (sel) Plof.Ink else accent.darker())
            }
        }
    }
}

private fun Color.darker() = Color(red * 0.62f, green * 0.62f, blue * 0.62f, alpha)
