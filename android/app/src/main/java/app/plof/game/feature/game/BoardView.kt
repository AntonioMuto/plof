package app.plof.game.feature.game

import androidx.compose.animation.core.Animatable
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateFloatAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.foundation.Canvas
import androidx.compose.foundation.gestures.awaitEachGesture
import androidx.compose.foundation.gestures.awaitFirstDown
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.BoxWithConstraints
import androidx.compose.foundation.layout.aspectRatio
import androidx.compose.foundation.layout.fillMaxSize
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.offset
import androidx.compose.foundation.layout.size
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.rememberCoroutineScope
import androidx.compose.runtime.rememberUpdatedState
import androidx.compose.runtime.setValue
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.drawBehind
import androidx.compose.ui.geometry.CornerRadius
import androidx.compose.ui.geometry.Offset
import androidx.compose.ui.geometry.Size
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.graphics.Path
import androidx.compose.ui.graphics.StrokeCap
import androidx.compose.ui.graphics.StrokeJoin
import androidx.compose.ui.graphics.drawscope.Stroke
import androidx.compose.ui.graphics.graphicsLayer
import androidx.compose.ui.input.pointer.pointerInput
import androidx.compose.ui.platform.LocalDensity
import androidx.compose.ui.unit.IntOffset
import androidx.compose.ui.unit.dp
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.game.Board
import app.plof.game.core.ui.DropStyle
import app.plof.game.core.ui.Haptics
import app.plof.game.core.ui.LocalLook
import app.plof.game.core.ui.WordFx
import app.plof.game.core.ui.Particles
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.theme.Plof
import kotlinx.coroutines.launch
import kotlin.math.hypot

/** Geometria della griglia in pixel. */
private class Geo(val pad: Float, val gap: Float, val cell: Float) {
    fun origin(i: Int) = Offset(pad + Board.col(i) * (cell + gap), pad + Board.row(i) * (cell + gap))
    fun center(i: Int) = origin(i) + Offset(cell / 2, cell / 2)
    fun column(x: Float) = ((x - pad + gap / 2) / (cell + gap)).toInt().coerceIn(0, Board.SIZE - 1)

    /** Cella sotto il dito: solo vicino al centro, così le diagonali non prendono le vicine. */
    fun hit(p: Offset): Int? {
        val col = ((p.x - pad) / (cell + gap)).toInt()
        val row = ((p.y - pad) / (cell + gap)).toInt()
        if (col !in 0 until Board.SIZE || row !in 0 until Board.SIZE) return null
        val i = Board.cell(row, col)
        val c = center(i)
        return if (hypot(p.x - c.x, p.y - c.y) <= cell * 0.46f) i else null
    }
}

@Composable
fun BoardView(
    ui: GameUi,
    particles: Particles,
    haptics: Haptics,
    onColumn: (Int) -> Unit,
    onWord: (List<Int>) -> Unit,
    onPathChange: (List<Int>) -> Unit,
    modifier: Modifier = Modifier,
) {
    BoxWithConstraints(modifier.fillMaxWidth().aspectRatio(1f)) {
        val density = LocalDensity.current
        val boardPx = constraints.maxWidth.toFloat()
        val geo = with(density) {
            val pad = 10.dp.toPx()
            val gap = 7.dp.toPx()
            Geo(pad, gap, (boardPx - 2 * pad - (Board.SIZE - 1) * gap) / Board.SIZE)
        }
        val cellDp = with(density) { geo.cell.toDp() }

        var path by remember { mutableStateOf(emptyList<Int>()) }
        var finger by remember { mutableStateOf<Offset?>(null) }
        var pressedCol by remember { mutableStateOf<Int?>(null) }
        // esito nascosto: quello che era sullo schermo quando è iniziata una nuova parola
        var hiddenFeedback by remember { mutableStateOf(-1L) }
        val state by rememberUpdatedState(ui)
        val sounds = LocalSounds.current
        val look = LocalLook.current
        val scope = rememberCoroutineScope()

        // esito della parola: il percorso resta colorato e sfuma
        val fade = remember { Animatable(0f) }
        val shake = remember { Animatable(0f) }
        LaunchedEffect(ui.feedback?.id, ui.feedback?.verdict) {
            val f = ui.feedback ?: return@LaunchedEffect
            when (f.verdict) {
                Verdict.Pending -> fade.snapTo(1f)
                Verdict.Valid -> {
                    haptics.confirm()
                    val long = Board.letters(state.grid, f.path) >= 6
                    sounds.play(if (long) Sfx.ValidBig else Sfx.Valid)
                    if (Board.letters(state.grid, f.path) >= 7) haptics.big()
                    val c = geo.center(f.path.last())
                    val colors = listOf(Plof.Gold, Plof.Ruby, Plof.Cream, Plof.Valid, Color(0xFF7FD6FF))
                    when (look.fx) {
                        WordFx.Sparkle -> particles.burst(c, 22 + 5 * f.path.size, colors, speed = geo.cell * 5f, sizePx = geo.cell * 0.16f)
                        // coriandoli: il doppio, più grandi e più lenti
                        WordFx.Confetti -> particles.burst(
                            c, 44 + 8 * f.path.size, colors + listOf(Color(0xFFB673F8), Color(0xFFFF9F1C)),
                            speed = geo.cell * 4f, sizePx = geo.cell * 0.22f,
                        )
                        WordFx.Gold -> particles.burst(
                            c, 50 + 8 * f.path.size, listOf(Plof.Gold, Color.White, Color(0xFFFFB627)),
                            speed = geo.cell * 5.5f, sizePx = geo.cell * 0.2f,
                        )
                        // fuochi d'artificio: uno scoppio su ogni lettera, uno dopo l'altro
                        WordFx.Fireworks -> launch {
                            for ((k, cell) in f.path.withIndex()) {
                                particles.burst(
                                    geo.center(cell), 14, listOf(colors[k % colors.size], Color.White),
                                    speed = geo.cell * 6f, sizePx = geo.cell * 0.13f,
                                )
                                kotlinx.coroutines.delay(55)
                            }
                        }
                    }
                    fade.snapTo(1f); fade.animateTo(0f, tween(600))
                }
                Verdict.Duplicate -> {
                    haptics.tick(); sounds.play(Sfx.Duplicate)
                    fade.snapTo(1f); fade.animateTo(0f, tween(600))
                }
                Verdict.Invalid, Verdict.TooShort -> {
                    haptics.reject(); sounds.play(Sfx.Invalid)
                    fade.snapTo(1f)
                    launch { fade.animateTo(0f, tween(650)) }
                    for (x in listOf(1f, -1f, 0.7f, -0.7f, 0.35f, 0f)) shake.animateTo(x, tween(45))
                }
            }
        }

        Box(
            Modifier
                .fillMaxSize()
                .drawBehind {
                    // vassoio e fessure
                    val r = CornerRadius(22.dp.toPx())
                    drawRoundRect(Color.Black.copy(alpha = 0.25f), Offset(0f, 4.dp.toPx()), size, r)
                    drawRoundRect(look.table, cornerRadius = r)
                    if (state.phase == Phase.Building) {
                        pressedCol?.let { c ->
                            val o = geo.origin(Board.cell(0, c))
                            drawRoundRect(
                                Plof.Gold.copy(alpha = 0.16f), Offset(o.x - geo.gap / 2, geo.pad / 2),
                                Size(geo.cell + geo.gap, size.height - geo.pad), CornerRadius(14.dp.toPx()),
                            )
                        }
                    }
                    for (i in 0 until Board.CELLS) {
                        val full = state.phase == Phase.Building && Board.isColumnFull(state.grid, Board.col(i))
                        drawRoundRect(
                            if (full) Color.Black.copy(alpha = 0.35f) else Color.Black.copy(alpha = 0.22f),
                            geo.origin(i), Size(geo.cell, geo.cell), CornerRadius(geo.cell * 0.2f),
                        )
                    }
                }
                .pointerInput(Unit) {
                    awaitEachGesture {
                        val down = awaitFirstDown()
                        when (state.phase) {
                            Phase.Building -> {
                                // la tessera cade al tocco, senza aspettare il rilascio
                                val col = geo.column(down.position.x)
                                pressedCol = col
                                if (!Board.isColumnFull(state.grid, col)) onColumn(col) else haptics.reject()
                                do {
                                    val ev = awaitPointerEvent()
                                } while (ev.changes.any { it.pressed })
                                pressedCol = null
                            }
                            Phase.Linking -> {
                                path = geo.hit(down.position)?.let { Board.step(state.grid, emptyList(), it) } ?: emptyList()
                                if (path.isNotEmpty()) {
                                    haptics.tick()
                                    sounds.note(0)
                                    // nuova parola: l'esito della precedente sparisce subito
                                    hiddenFeedback = state.feedback?.id ?: -1L
                                    scope.launch { shake.snapTo(0f) }
                                }
                                onPathChange(path)
                                finger = down.position
                                down.consume()
                                while (true) {
                                    val ev = awaitPointerEvent()
                                    val ch = ev.changes.firstOrNull { it.id == down.id } ?: break
                                    if (!ch.pressed) break
                                    finger = ch.position
                                    val cell = geo.hit(ch.position)
                                    if (cell != null) {
                                        val next = Board.step(state.grid, path, cell)
                                        if (next != path) {
                                            if (next.size > path.size) { haptics.tick(); sounds.note(next.size - 1) }
                                            path = next
                                            onPathChange(path)
                                        }
                                    }
                                    ch.consume()
                                }
                                if (path.isNotEmpty()) onWord(path)
                                path = emptyList()
                                finger = null
                                onPathChange(path)
                            }
                            else -> Unit
                        }
                    }
                },
        ) {
            val fb = ui.feedback?.takeIf { it.id != hiddenFeedback }
            for (i in 0 until Board.CELLS) {
                val letter = ui.grid[i]
                if (letter.isEmpty()) continue
                val inPath = i in path
                val inFeedback = fb != null && i in fb.path
                val tint = when {
                    inPath -> look.trail
                    inFeedback -> when (fb!!.verdict) {
                        Verdict.Valid -> Plof.Valid
                        Verdict.Duplicate -> Plof.Duplicate
                        Verdict.Invalid, Verdict.TooShort -> Plof.Invalid
                        Verdict.Pending -> Plof.Cream
                    }.copy(alpha = fade.value)
                    else -> null
                }
                FallingTile(
                    letter = letter,
                    points = ui.values[letter],
                    dropKey = ui.drops[i] ?: 0L,
                    fallFrom = geo.origin(i).y + geo.cell,
                    origin = geo.origin(i),
                    sizeDp = cellDp,
                    selected = inPath,
                    glow = tint,
                    shakeX = if (inFeedback && (fb!!.verdict == Verdict.Invalid || fb.verdict == Verdict.TooShort)) shake.value * geo.cell * 0.12f else 0f,
                    auto = i in ui.autoCells,
                    style = look.drop,
                    onLand = {
                        particles.dust(geo.origin(i) + Offset(geo.cell / 2, geo.cell), geo.cell, geo.cell * 0.12f)
                        haptics.drop()
                        sounds.play(Sfx.Drop, rate = 1.25f - 0.08f * Board.row(i))
                    },
                )
            }

            // scia del dito
            Canvas(Modifier.fillMaxSize()) {
                if (path.isEmpty()) return@Canvas
                val p = Path()
                path.forEachIndexed { k, c ->
                    val o = geo.center(c)
                    if (k == 0) p.moveTo(o.x, o.y) else p.lineTo(o.x, o.y)
                }
                finger?.let { p.lineTo(it.x, it.y) }
                // scia leggera: bagliore largo e trasparente, filo luminoso sottile; le lettere restano leggibili
                val w = geo.cell * 0.22f
                drawPath(p, look.trail.copy(alpha = 0.16f), style = Stroke(w * 2.4f, cap = StrokeCap.Round, join = StrokeJoin.Round))
                drawPath(p, look.trail.copy(alpha = 0.38f), style = Stroke(w, cap = StrokeCap.Round, join = StrokeJoin.Round))
                drawPath(p, Color.White.copy(alpha = 0.7f), style = Stroke(w * 0.22f, cap = StrokeCap.Round, join = StrokeJoin.Round))
                finger?.let { drawCircle(look.trail.copy(alpha = 0.35f), w * 1.3f, it) }
            }
        }
    }
}

@Composable
private fun FallingTile(
    letter: String,
    points: Int?,
    dropKey: Long,
    fallFrom: Float,
    origin: Offset,
    sizeDp: androidx.compose.ui.unit.Dp,
    selected: Boolean,
    glow: Color?,
    shakeX: Float,
    auto: Boolean,
    style: DropStyle,
    onLand: () -> Unit,
) {
    val fall = remember { Animatable(0f) }
    val squash = remember { Animatable(1f) }
    val alpha = remember { Animatable(1f) }
    val sway = remember { Animatable(0f) }
    LaunchedEffect(dropKey) {
        if (dropKey == 0L) return@LaunchedEffect
        var landed = false
        val spec = when (style) {
            DropStyle.Bounce -> spring<Float>(dampingRatio = 0.48f, stiffness = 520f)
            DropStyle.Fade -> spring(dampingRatio = 1f, stiffness = 900f)
            DropStyle.Feather -> spring(dampingRatio = 0.9f, stiffness = 140f)
        }
        when (style) {
            // dissolvenza: compare quasi sul posto
            DropStyle.Fade -> { fall.snapTo(-fallFrom * 0.12f); alpha.snapTo(0f); launch { alpha.animateTo(1f, tween(260)) } }
            // piuma: scende lenta ondeggiando
            DropStyle.Feather -> {
                fall.snapTo(-fallFrom)
                launch {
                    for (x in listOf(8f, -7f, 5f, -3f, 0f)) sway.animateTo(x, tween(150))
                }
            }
            DropStyle.Bounce -> fall.snapTo(-fallFrom)
        }
        fall.animateTo(0f, spec) {
            if (!landed && value >= -1f) {
                landed = true
                onLand()
                launch {
                    squash.snapTo(0.84f)
                    squash.animateTo(1f, spring(dampingRatio = 0.35f, stiffness = 700f))
                }
            }
        }
    }
    val lift by animateFloatAsState(
        if (selected) 1.1f else 1f, spring(Spring.DampingRatioMediumBouncy, Spring.StiffnessMediumLow), label = "lift",
    )
    Box(
        Modifier
            .offset { IntOffset((origin.x + shakeX).toInt(), (origin.y + fall.value).toInt()) }
            .size(sizeDp)
            .graphicsLayer {
                this.alpha = alpha.value
                rotationZ = sway.value
                scaleX = lift * (2f - squash.value)
                scaleY = lift * squash.value
                transformOrigin = androidx.compose.ui.graphics.TransformOrigin(0.5f, 1f)
            },
    ) {
        Tile(letter, points, sizeDp, glow = glow, auto = auto)
    }
}
