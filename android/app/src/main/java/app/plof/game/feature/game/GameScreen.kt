package app.plof.game.feature.game

import androidx.activity.compose.BackHandler
import androidx.compose.animation.AnimatedContent
import androidx.compose.animation.core.Spring
import androidx.compose.animation.core.animateIntAsState
import androidx.compose.animation.core.spring
import androidx.compose.animation.core.tween
import androidx.compose.animation.fadeIn
import androidx.compose.animation.fadeOut
import androidx.compose.animation.scaleIn
import androidx.compose.animation.scaleOut
import androidx.compose.animation.slideInVertically
import androidx.compose.animation.togetherWith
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
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.systemBarsPadding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyRow
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.produceState
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.runtime.withFrameMillis
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalView
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import androidx.lifecycle.compose.collectAsStateWithLifecycle
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Music
import app.plof.game.core.audio.Sfx
import app.plof.game.core.audio.Sounds
import kotlinx.coroutines.delay
import androidx.compose.runtime.DisposableEffect
import androidx.compose.runtime.LaunchedEffect
import app.plof.game.core.game.Board
import app.plof.game.core.ui.FeltBackground
import app.plof.game.core.ui.Haptics
import app.plof.game.core.ui.ParticleLayer
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.TimeBar
import app.plof.game.core.ui.Tile
import app.plof.game.core.ui.rememberParticles
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlin.math.ceil

/** Ora del telefono aggiornata a ogni fotogramma, solo mentre serve. */
@Composable
private fun rememberNow(active: Boolean): Long {
    val now by produceState(System.currentTimeMillis(), active) {
        while (active) withFrameMillis { value = System.currentTimeMillis() }
    }
    return now
}

@Composable
fun GameScreen(vm: GameViewModel, onExit: () -> Unit, onDailyBoard: () -> Unit) {
    val ui by vm.ui.collectAsStateWithLifecycle()
    val particles = rememberParticles()
    val haptics = Haptics(LocalView.current, app.plof.game.core.data.LocalSettings.current.vibration)
    var livePath by remember { mutableStateOf(emptyList<Int>()) }

    BackHandler(onBack = onExit)
    GameAudio(ui, LocalSounds.current)

    FeltBackground {
        if (ui.phase == Phase.Done && ui.result != null) {
            val (label, action) = when (vm.kind) {
                is GameKind.Practice -> stringResource(R.string.play_again) to vm::start
                is GameKind.Daily -> stringResource(R.string.daily_board) to onDailyBoard
                is GameKind.MatchRound -> stringResource(R.string.back_to_match) to onExit
            }
            val rival by vm.rival.collectAsStateWithLifecycle()
            SummaryScreen(ui.result!!, ui.values, rival, primary = label, onPrimary = action, onHome = onExit)
            return@FeltBackground
        }
        Column(
            Modifier.fillMaxSize().systemBarsPadding().padding(horizontal = 18.dp),
            horizontalAlignment = Alignment.CenterHorizontally,
        ) {
            TopBar(ui, onExit)
            Spacer(Modifier.height(10.dp))
            Box(Modifier.fillMaxWidth().height(132.dp), contentAlignment = Alignment.Center) {
                when (ui.phase) {
                    Phase.Building -> TileQueue(ui)
                    Phase.Linking, Phase.Finishing -> WordPreview(ui, livePath)
                    Phase.Countdown -> Text(stringResource(R.string.get_ready), style = MaterialTheme.typography.titleLarge, color = Plof.Cream)
                    else -> Unit
                }
            }
            Box(contentAlignment = Alignment.Center) {
                BoardView(
                    ui, particles, haptics,
                    onColumn = vm::tapColumn,
                    onWord = vm::submit,
                    onPathChange = { livePath = it },
                )
                ParticleLayer(particles, Modifier.matchParentSize())
                if (ui.phase == Phase.Countdown) Countdown(ui.linkStart)
            }
            Spacer(Modifier.height(16.dp))
            when (ui.phase) {
                Phase.Building -> Hint(stringResource(R.string.tap_column))
                Phase.Linking, Phase.Finishing -> FoundRow(ui)
                Phase.Error -> ErrorBox(ui.error, onRetry = vm::retry)
                else -> Unit
            }
            Spacer(Modifier.weight(1f))
            if (ui.phase == Phase.Linking) {
                PlofButton(
                    stringResource(R.string.finish), vm::finish,
                    color = Plof.FeltLight, edge = Plof.FeltDeep, modifier = Modifier.padding(bottom = 12.dp),
                )
            }
        }
    }
}

/**
 * Musica e avvisi del tempo. Gli avvisi sono discreti: due tic di legno quando la tessera sta
 * per cadere da sola, un battito morbido a ogni secondo negli ultimi 10 (la musica si abbassa).
 */
@Composable
private fun GameAudio(ui: GameUi, sounds: Sounds) {
    DisposableEffect(Unit) { onDispose { sounds.duck(1f) } }
    val done = ui.phase == Phase.Done
    LaunchedEffect(done) { sounds.music(if (done) Music.Menu else Music.Game) }
    // tessera in scadenza
    LaunchedEffect(ui.deadline) {
        if (ui.phase != Phase.Building || ui.deadline <= 0) return@LaunchedEffect
        for ((before, vol) in listOf(1000L to 0.7f, 500L to 1f)) {
            val wait = ui.deadline - before - System.currentTimeMillis()
            if (wait < -150) continue
            delay(wait.coerceAtLeast(0))
            sounds.play(Sfx.Tick, vol)
        }
    }
    // posa automatica
    var autos by remember { mutableStateOf(ui.autoCells.size) }
    LaunchedEffect(ui.autoCells.size) {
        if (ui.autoCells.size > autos) sounds.play(Sfx.Auto)
        autos = ui.autoCells.size
    }
    // conto alla rovescia: un rintocco a ogni secondo, accordo al via
    LaunchedEffect(ui.phase) {
        when (ui.phase) {
            Phase.Countdown -> {
                if (ui.linkStart - System.currentTimeMillis() > 500) sounds.play(Sfx.Count)
                while (true) {
                    val left = ui.linkStart - System.currentTimeMillis()
                    if (left <= 0) break
                    val inSecond = left % 1000
                    delay(if (inSecond == 0L) 1000 else inSecond)
                    if (ui.linkStart - System.currentTimeMillis() > 200) sounds.play(Sfx.Count)
                }
            }
            Phase.Linking -> sounds.play(Sfx.Go)
            Phase.Finishing -> sounds.play(Sfx.End)
            else -> Unit
        }
    }
    // ultimi 10 secondi: battito, un po' più presente man mano
    LaunchedEffect(ui.phase == Phase.Linking) {
        if (ui.phase != Phase.Linking || ui.linkEnd <= 0) return@LaunchedEffect
        for (s in 10 downTo 1) {
            val wait = ui.linkEnd - s * 1000L - System.currentTimeMillis()
            if (wait < -300) continue
            delay(wait.coerceAtLeast(0))
            if (s == 10) sounds.duck(0.45f)
            sounds.play(Sfx.Heart, 0.55f + 0.045f * (10 - s))
        }
    }
    LaunchedEffect(ui.phase) {
        if (ui.phase != Phase.Linking) sounds.duck(1f)
    }
}

@Composable
private fun TopBar(ui: GameUi, onExit: () -> Unit) {
    val score by animateIntAsState(ui.score, tween(500), label = "score")
    Row(Modifier.fillMaxWidth().padding(top = 8.dp), verticalAlignment = Alignment.CenterVertically) {
        Box(
            Modifier.size(44.dp).clip(CircleShape).background(Color.Black.copy(alpha = 0.25f)).clickable(onClick = onExit),
            contentAlignment = Alignment.Center,
        ) { Text("✕", color = Plof.Cream, fontSize = 18.sp) }
        Spacer(Modifier.width(12.dp))
        Box(Modifier.weight(1f)) {
            if (ui.phase == Phase.Linking || ui.phase == Phase.Finishing) {
                val now = rememberNow(ui.phase == Phase.Linking)
                val total = (ui.linkEnd - ui.linkStart).coerceAtLeast(1)
                val left = (ui.linkEnd - now).coerceAtLeast(0)
                Column {
                    TimeBar(left.toFloat() / total, Modifier.fillMaxWidth().height(14.dp))
                    Text(
                        "${ceil(left / 1000.0).toInt()} s", color = Plof.Cream.copy(alpha = 0.8f),
                        style = MaterialTheme.typography.labelMedium, modifier = Modifier.padding(top = 2.dp),
                    )
                }
            }
        }
        Spacer(Modifier.width(12.dp))
        Column(horizontalAlignment = Alignment.End) {
            Text(score.toString(), fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 34.sp, color = Plof.Gold)
            Text(pluralStringResource(R.plurals.words_count, ui.found.size, ui.found.size), style = MaterialTheme.typography.labelMedium, color = Plof.Cream.copy(alpha = 0.8f))
        }
    }
}

/** Tessera da posare con la barra dei 3 secondi, e l'anteprima della successiva. */
@Composable
private fun TileQueue(ui: GameUi) {
    val now = rememberNow(ui.deadline > 0)
    Row(verticalAlignment = Alignment.CenterVertically, horizontalArrangement = Arrangement.Center) {
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            AnimatedContent(
                ui.current to ui.currentIndex,
                transitionSpec = {
                    (slideInVertically(spring(Spring.DampingRatioMediumBouncy)) { -it / 2 } + fadeIn()) togetherWith
                        (scaleOut(targetScale = 0.6f) + fadeOut(tween(120)))
                },
                label = "current",
            ) { (letter, _) ->
                Box(Modifier.size(92.dp), contentAlignment = Alignment.Center) {
                    if (letter != null) Tile(letter, ui.values[letter], 88.dp)
                }
            }
            Spacer(Modifier.height(8.dp))
            val left = if (ui.deadline > 0) (ui.deadline - now).coerceAtLeast(0) else 3000
            TimeBar(left / 3000f, Modifier.width(92.dp).height(8.dp))
        }
        Spacer(Modifier.width(26.dp))
        Column(horizontalAlignment = Alignment.CenterHorizontally) {
            Text(stringResource(R.string.next), style = MaterialTheme.typography.labelMedium, color = Plof.Cream.copy(alpha = 0.7f))
            Spacer(Modifier.height(4.dp))
            Box(Modifier.size(54.dp), contentAlignment = Alignment.Center) {
                ui.preview?.let { Tile(it, ui.values[it], 50.dp, modifier = Modifier) }
            }
        }
    }
}

/** La parola che si sta formando, con i punti; poi l'esito dell'ultima inviata. */
@Composable
private fun WordPreview(ui: GameUi, path: List<Int>) {
    val fb = ui.feedback
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        if (path.isNotEmpty()) {
            Text(Board.word(ui.grid, path), fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 40.sp, color = Plof.Cream)
            if (Board.letters(ui.grid, path) >= Board.MIN_LETTERS) {
                Text(
                    stringResource(R.string.points_short, Board.points(ui.grid, path, ui.values)),
                    style = MaterialTheme.typography.titleMedium, color = Plof.Gold,
                )
            }
        } else if (fb != null) {
            AnimatedContent(fb, transitionSpec = { scaleIn(spring(Spring.DampingRatioHighBouncy)) togetherWith fadeOut() }, label = "fb") { f ->
                Column(horizontalAlignment = Alignment.CenterHorizontally) {
                    val color = when (f.verdict) {
                        Verdict.Valid -> Plof.Valid
                        Verdict.Duplicate -> Plof.Duplicate
                        Verdict.Pending -> Plof.Cream
                        else -> Plof.Invalid
                    }
                    Text(f.word, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 40.sp, color = color)
                    val sub = when (f.verdict) {
                        Verdict.Valid -> "+${f.points}"
                        Verdict.Duplicate -> stringResource(R.string.duplicate)
                        Verdict.Invalid -> stringResource(R.string.invalid)
                        Verdict.TooShort -> stringResource(R.string.too_short)
                        Verdict.Pending -> ""
                    }
                    Text(sub, style = MaterialTheme.typography.titleLarge, color = color)
                }
            }
        } else {
            Text(stringResource(R.string.link_hint), style = MaterialTheme.typography.titleMedium, color = Plof.Cream.copy(alpha = 0.8f))
        }
    }
}

@Composable
private fun FoundRow(ui: GameUi) {
    LazyRow(horizontalArrangement = Arrangement.spacedBy(8.dp), modifier = Modifier.fillMaxWidth()) {
        items(ui.found, key = { it.first }) { (w, p) ->
            Row(
                Modifier.animateItem().clip(RoundedCornerShape(12.dp)).background(Color.Black.copy(alpha = 0.25f))
                    .padding(horizontal = 12.dp, vertical = 6.dp),
                verticalAlignment = Alignment.CenterVertically,
            ) {
                Text(w, fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, color = Plof.Cream, fontSize = 16.sp)
                Spacer(Modifier.width(6.dp))
                Text("+$p", color = Plof.Gold, style = MaterialTheme.typography.labelMedium)
            }
        }
    }
}

@Composable
private fun Hint(text: String) {
    Text(text, style = MaterialTheme.typography.bodyLarge, color = Plof.Cream.copy(alpha = 0.75f))
}

/** 3, 2, 1, Via! con un rimbalzo a ogni numero. */
@Composable
private fun Countdown(linkStart: Long) {
    val now = rememberNow(true)
    val left = ((linkStart - now) / 1000.0)
    val label = if (left > 0) ceil(left).toInt().toString() else stringResource(R.string.go)
    AnimatedContent(
        label,
        transitionSpec = { scaleIn(spring(Spring.DampingRatioHighBouncy, Spring.StiffnessMedium), initialScale = 2f) + fadeIn() togetherWith fadeOut(tween(150)) },
        label = "count",
    ) { t ->
        Text(t, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 110.sp, color = Plof.Gold)
    }
}

@Composable
private fun ErrorBox(code: String?, onRetry: () -> Unit) {
    Column(horizontalAlignment = Alignment.CenterHorizontally) {
        Text(
            if (code == "NETWORK") stringResource(R.string.error_network) else stringResource(R.string.error_generic, code ?: "?"),
            color = Plof.Cream, style = MaterialTheme.typography.bodyLarge,
        )
        Spacer(Modifier.height(12.dp))
        PlofButton(stringResource(R.string.retry), onRetry)
    }
}
