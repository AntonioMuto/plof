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
import androidx.compose.ui.text.style.TextDecoration
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.game.Board
import app.plof.game.core.network.FoundWord
import app.plof.game.core.network.RoundResult
import app.plof.game.core.ui.PlayerPortrait
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.launch

/** Le parole dell'altro: avversario del match o primo della sfida del giorno. */
sealed interface Rival {
    data object None : Rival
    data object Loading : Rival
    /** L'avversario non ha ancora giocato questo round. */
    data object Waiting : Rival
    /** Sfida del giorno: il primo in classifica sei tu. */
    data object YouAreFirst : Rival
    data class Ready(
        val name: String,
        val avatarId: String?,
        val botId: String?,
        val score: Int,
        val words: List<FoundWord>,
        val top: Boolean, // primo della sfida del giorno (non avversario)
        val grid: List<String> = emptyList(), // la sua griglia: le stesse lettere cadono in un altro ordine
    ) : Rival
}

private val RivalColor = Color(0xFF8FB8FF)

@Composable
fun SummaryScreen(
    result: RoundResult,
    values: Map<String, Int>,
    rival: Rival,
    primary: String,
    onPrimary: () -> Unit,
    onHome: () -> Unit,
    title: String? = null, // resoconto di un round già giocato: niente fanfara
) {
    val count = remember { Animatable(0f) }
    val pop = remember { Animatable(0.3f) }
    val sounds = LocalSounds.current
    LaunchedEffect(result) {
        if (title == null) sounds.play(Sfx.Result)
        launch { pop.animateTo(1f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessLow)) }
        count.animateTo(result.score.toFloat(), tween(1100, easing = FastOutSlowInEasing))
    }
    val mine = remember(result) { result.words.sortedByDescending { it.points } }
    val missed = remember(result) { result.missed.take(10) }
    val theirs = (rival as? Rival.Ready)?.words?.sortedByDescending { it.points }.orEmpty()
    val common = remember(mine, theirs) { mine.map { it.word }.toSet() intersect theirs.map { it.word }.toSet() }
    // parola mostrata sulla griglia: all'inizio la migliore sfuggita, altrimenti la migliore trovata
    var shown by remember(result) { mutableStateOf(missed.firstOrNull() ?: mine.firstOrNull()) }
    var filter by remember { mutableStateOf("mine") }
    var onRivalGrid by remember(result) { mutableStateOf(false) } // la parola mostrata è dell'avversario
    val scroll = rememberScrollState()
    val scope = rememberCoroutineScope()
    var boardTop by remember { mutableIntStateOf(0) }
    // scegliere una parola in fondo alla lista riporta su la griglia, così il percorso si vede
    val pickOn: (Boolean) -> (FoundWord) -> Unit = { rivalGrid -> { w ->
        shown = w
        onRivalGrid = rivalGrid
        sounds.play(Sfx.Tap)
        if (scroll.value > boardTop) scope.launch { scroll.animateScrollTo(boardTop) }
    } }
    val pick = pickOn(false)
    val rivalGrid = (rival as? Rival.Ready)?.grid?.takeIf { it.size == Board.CELLS }
    val grid = if (onRivalGrid && rivalGrid != null) rivalGrid else result.grid

    Column(
        Modifier.fillMaxSize().systemBarsPadding().verticalScroll(scroll).padding(22.dp),
        horizontalAlignment = Alignment.CenterHorizontally,
    ) {
        Spacer(Modifier.height(10.dp))
        Text(title ?: stringResource(R.string.round_over), style = MaterialTheme.typography.headlineMedium, color = Plof.Cream)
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
        RivalLine(rival, result.score)
        Spacer(Modifier.height(20.dp))

        val w = shown
        if (grid.size == Board.CELLS && w != null) {
            val color = when {
                onRivalGrid -> RivalColor
                mine.any { it.word == w.word } -> Plof.Valid
                else -> Plof.Gold
            }
            Section(null, Modifier.onGloballyPositioned { boardTop = it.positionInParent().y.toInt() }) {
                Row(Modifier.fillMaxWidth(), verticalAlignment = Alignment.CenterVertically) {
                    Text(w.word, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 26.sp, color = color)
                    Spacer(Modifier.weight(1f))
                    Text("+${w.points}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp, color = Plof.Cream)
                }
                Text(
                    if (onRivalGrid && rival is Rival.Ready) stringResource(R.string.rival_grid, rival.name)
                    else stringResource(R.string.tap_word_hint),
                    style = MaterialTheme.typography.labelMedium, color = Plof.Cream.copy(alpha = 0.65f))
                Spacer(Modifier.height(10.dp))
                PathBoard(grid, values, w.path, color)
            }
            Spacer(Modifier.height(16.dp))
        }

        // prima le parole sfuggite: è lì che si impara qualcosa
        if (missed.isNotEmpty()) {
            Section(stringResource(R.string.missed)) { Chips(missed, Plof.Gold, shown, emptySet(), pick) }
            Spacer(Modifier.height(16.dp))
        }

        Section(stringResource(R.string.words_found)) {
            if (rival is Rival.Ready) {
                Segmented(
                    listOf(
                        "mine" to stringResource(R.string.filter_mine, mine.size),
                        "theirs" to stringResource(R.string.filter_theirs, rival.name, theirs.size),
                    ),
                    filter, { filter = it },
                )
                Spacer(Modifier.height(12.dp))
            }
            val showTheirs = filter == "theirs" && rival is Rival.Ready
            val list = if (showTheirs) theirs else mine
            val accent = if (filter == "theirs" && rival is Rival.Ready) RivalColor else Plof.Valid
            if (list.isEmpty()) {
                Text(
                    stringResource(if (filter == "theirs") R.string.no_words_theirs else R.string.no_words),
                    color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.bodyMedium,
                )
            } else {
                Chips(list, accent, shown, if (rival is Rival.Ready && !rival.top) common else emptySet(), pickOn(showTheirs && rivalGrid != null))
                if (rival is Rival.Ready && !rival.top && common.isNotEmpty()) {
                    Spacer(Modifier.height(8.dp))
                    Text(stringResource(R.string.common_words_hint), color = Plof.Cream.copy(alpha = 0.6f), style = MaterialTheme.typography.labelMedium)
                }
            }
        }
        Spacer(Modifier.height(28.dp))
        PlofButton(primary, onPrimary)
        Spacer(Modifier.height(14.dp))
        PlofButton(stringResource(R.string.home), onHome, color = Plof.FeltLight, edge = Plof.FeltDeep)
        Spacer(Modifier.height(12.dp))
    }
}

/** Sotto il punteggio: come è andata contro l'altro. */
@Composable
private fun RivalLine(rival: Rival, myScore: Int) {
    val text = when (rival) {
        Rival.None -> return
        Rival.Loading -> stringResource(R.string.rival_loading)
        Rival.Waiting -> stringResource(R.string.rival_waiting)
        Rival.YouAreFirst -> stringResource(R.string.rival_you_first)
        is Rival.Ready -> if (rival.top) stringResource(R.string.rival_top, rival.name, rival.score)
        else stringResource(R.string.rival_score, rival.name, rival.score)
    }
    Row(
        Modifier.padding(top = 12.dp).clip(RoundedCornerShape(50)).background(Color.Black.copy(alpha = 0.25f))
            .padding(horizontal = 12.dp, vertical = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        if (rival is Rival.Ready) {
            PlayerPortrait(rival.avatarId, rival.botId, 26.dp)
            Spacer(Modifier.width(8.dp))
        }
        val color = when {
            rival is Rival.Ready && !rival.top && myScore > rival.score -> Plof.Valid
            rival is Rival.Ready && !rival.top && myScore < rival.score -> Plof.Invalid
            rival == Rival.YouAreFirst -> Plof.Gold
            else -> Plof.Cream
        }
        Text(text, color = color, style = MaterialTheme.typography.labelLarge)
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
private fun Chips(words: List<FoundWord>, accent: Color, selected: FoundWord?, common: Set<String>, onPick: (FoundWord) -> Unit) {
    FlowRow(horizontalArrangement = Arrangement.spacedBy(8.dp), verticalArrangement = Arrangement.spacedBy(8.dp)) {
        for (w in words) {
            val sel = selected?.word == w.word
            val shared = w.word in common
            Row(
                Modifier.clip(RoundedCornerShape(12.dp))
                    .background(if (sel) accent else Plof.Cream.copy(alpha = if (shared) 0.55f else 1f))
                    .border(2.dp, if (sel) Color.White.copy(alpha = 0.7f) else Color.Transparent, RoundedCornerShape(12.dp))
                    .clickable(enabled = w.path.isNotEmpty()) { onPick(w) }
                    .padding(horizontal = 12.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(
                    w.word, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 16.sp, color = Plof.Ink,
                    textDecoration = if (shared) TextDecoration.LineThrough else null,
                )
                Spacer(Modifier.width(6.dp))
                Text("${w.points}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 14.sp, color = if (sel) Plof.Ink else accent.darker())
            }
        }
    }
}

private fun Color.darker() = Color(red * 0.62f, green * 0.62f, blue * 0.62f, alpha)
