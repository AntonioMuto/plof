package app.plof.game.feature.match

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.clickable
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.rememberScrollState
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.foundation.verticalScroll
import androidx.compose.material.icons.Icons
import androidx.compose.material.icons.rounded.Add
import androidx.compose.material.icons.rounded.Bolt
import androidx.compose.material.icons.rounded.Diamond
import androidx.compose.material.icons.rounded.Group
import androidx.compose.material.icons.rounded.Lock
import androidx.compose.material.icons.rounded.SmartToy
import androidx.compose.material3.Icon
import androidx.compose.material3.AlertDialog
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.TextButton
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
import androidx.compose.ui.graphics.vector.ImageVector
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.audio.LocalSounds
import app.plof.game.core.audio.Sfx
import app.plof.game.core.network.BotDto
import app.plof.game.core.network.CreateMatchIn
import app.plof.game.core.network.MatchDto
import app.plof.game.core.network.MatchRecap
import app.plof.game.core.network.RoundResult
import app.plof.game.core.network.PlofApi
import app.plof.game.core.ui.ErrorRetry
import app.plof.game.core.ui.FeltBackground
import app.plof.game.core.ui.Loading
import app.plof.game.core.ui.LocalLook
import app.plof.game.core.ui.PlayerPortrait
import app.plof.game.core.ui.Portrait
import app.plof.game.core.ui.botPortrait
import app.plof.game.core.ui.Panel
import app.plof.game.core.ui.PlofButton
import app.plof.game.core.ui.PlofScreen
import app.plof.game.core.ui.RoundIcon
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.code
import app.plof.game.core.ui.errorText
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import app.plof.game.feature.game.Rival
import app.plof.game.feature.game.SummaryScreen
import app.plof.game.feature.home.untilText
import kotlinx.coroutines.launch

// ------------------------------------------------------------------ elenco

@Composable
fun MatchesScreen(api: PlofApi, onBack: () -> Unit, onOpen: (String) -> Unit, onNew: () -> Unit) {
    var status by remember { mutableStateOf("active") }
    var list by remember { mutableStateOf<List<MatchDto>?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }
    LaunchedEffect(status, attempt) {
        list = null
        error = null
        runCatching { api.matches(status) }.onSuccess { list = it }.onFailure { error = it.code() }
    }
    PlofScreen(
        stringResource(R.string.my_matches), onBack,
        actions = { RoundIcon(Icons.Rounded.Add, stringResource(R.string.new_match), onNew, tint = Plof.Gold) },
    ) {
        Segmented(listOf("active" to stringResource(R.string.active), "finished" to stringResource(R.string.finished)), status, { status = it })
        Spacer(Modifier.height(12.dp))
        val l = list
        when {
            error != null -> ErrorRetry(error) { attempt++ }
            l == null -> Loading()
            l.isEmpty() -> Column(Modifier.fillMaxWidth().padding(24.dp), horizontalAlignment = Alignment.CenterHorizontally) {
                Text(stringResource(R.string.no_matches), color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.bodyLarge)
                Spacer(Modifier.height(16.dp))
                PlofButton(stringResource(R.string.new_match), onNew)
            }
            else -> LazyColumn(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(8.dp)) {
                items(l, key = { it.id }) { m -> MatchRow(m) { onOpen(m.id) } }
            }
        }
    }
}

@Composable
private fun MatchRow(m: MatchDto, onClick: () -> Unit) {
    val sounds = LocalSounds.current
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp))
            .background(if (m.yourTurn) Plof.Gold.copy(alpha = 0.22f) else Color.Black.copy(alpha = 0.22f))
            .clickable { sounds.play(Sfx.Tap); onClick() }
            .padding(14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(Modifier.size(46.dp)) {
            OpponentPortrait(m, 44.dp)
            Box(
                Modifier.align(Alignment.BottomEnd).size(20.dp).clip(CircleShape).background(modeColor(m.mode)),
                contentAlignment = Alignment.Center,
            ) { Icon(modeIcon(m.mode), null, tint = Color.White, modifier = Modifier.size(13.dp)) }
        }
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(
                m.opponent?.nickname ?: stringResource(R.string.searching), color = Plof.Cream,
                style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis,
            )
            Text(statusText(m), color = if (m.yourTurn) Plof.Gold else Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.bodySmall)
        }
        Text("${m.roundsWon} – ${m.roundsLost}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 20.sp, color = Plof.Cream)
    }
}

@Composable
private fun statusText(m: MatchDto): String = when {
    m.result == "win" -> stringResource(R.string.result_win)
    m.result == "loss" -> stringResource(R.string.result_loss)
    m.result == "draw" -> stringResource(R.string.result_draw)
    m.status == "expired" -> stringResource(R.string.status_expired)
    m.status == "declined" -> stringResource(R.string.status_declined)
    m.status == "void" -> stringResource(R.string.status_void)
    m.invited -> stringResource(R.string.invited_you)
    m.opponent == null -> stringResource(R.string.searching)
    m.yourTurn -> stringResource(R.string.your_turn)
    else -> stringResource(R.string.their_turn)
}

private fun modeIcon(mode: String): ImageVector = when (mode) {
    "bot" -> Icons.Rounded.SmartToy
    "friend" -> Icons.Rounded.Group
    "rubies" -> Icons.Rounded.Diamond
    else -> Icons.Rounded.Bolt
}

private fun modeColor(mode: String): Color = when (mode) {
    "bot" -> Color(0xFF3E7CB1)
    "friend" -> Color(0xFF7A5BC7)
    "rubies" -> Plof.Ruby
    else -> Color(0xFFE0782F)
}

// ------------------------------------------------------------------ nuovo match

@Composable
fun NewMatchScreen(api: PlofApi, lang: String, startMode: String, onBack: () -> Unit, onCreated: (String) -> Unit) {
    var mode by remember { mutableStateOf(startMode) }
    var busy by remember { mutableStateOf(false) }
    var error by remember { mutableStateOf<String?>(null) }
    val scope = rememberCoroutineScope()
    fun create(req: CreateMatchIn) {
        if (busy) return
        busy = true
        error = null
        scope.launch {
            runCatching { api.createMatch(req) }
                .onSuccess { onCreated(it.id) }
                .onFailure { error = it.code() }
            busy = false
        }
    }
    val title = when (mode) {
        "bot" -> stringResource(R.string.vs_bot)
        "friend" -> stringResource(R.string.vs_friend)
        "rubies" -> stringResource(R.string.rubies_match)
        else -> stringResource(R.string.quick_match)
    }
    PlofScreen(title, onBack) {
        Segmented(
            listOf(
                "bot" to stringResource(R.string.mode_bot), "random" to stringResource(R.string.mode_random),
                "friend" to stringResource(R.string.mode_friend), "rubies" to stringResource(R.string.mode_rubies),
            ),
            mode, { mode = it; error = null },
        )
        Spacer(Modifier.height(14.dp))
        if (error != null) {
            Text(errorText(error), color = Plof.Invalid, style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(bottom = 10.dp))
        }
        when (mode) {
            "bot" -> BotPicker(api, lang, busy) { create(CreateMatchIn(lang, "bot", botId = it)) }
            "friend" -> FriendForm(busy) { create(CreateMatchIn(lang, "friend", opponentNickname = it)) }
            "rubies" -> RubiesForm(busy) { create(CreateMatchIn(lang, "rubies", stake = it)) }
            else -> Column(Modifier.fillMaxWidth()) {
                Panel {
                    Text(stringResource(R.string.quick_match_sub), color = Plof.Cream, style = MaterialTheme.typography.bodyLarge)
                }
                Spacer(Modifier.height(16.dp))
                PlofButton(stringResource(R.string.start), { create(CreateMatchIn(lang, "random")) }, enabled = !busy)
            }
        }
    }
}

@Composable
private fun BotPicker(api: PlofApi, lang: String, busy: Boolean, onPick: (String) -> Unit) {
    var bots by remember { mutableStateOf<List<BotDto>?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }
    LaunchedEffect(attempt) {
        error = null
        runCatching { api.bots(lang) }.onSuccess { bots = it.sortedBy { b -> b.level } }.onFailure { error = it.code() }
    }
    val b = bots
    when {
        error != null -> ErrorRetry(error) { attempt++ }
        b == null -> Loading()
        else -> Column(Modifier.verticalScroll(rememberScrollState()), verticalArrangement = Arrangement.spacedBy(8.dp)) {
            Text(stringResource(R.string.pick_bot), color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.titleMedium)
            val sounds = LocalSounds.current
            for (bot in b) {
                Row(
                    Modifier.fillMaxWidth().clip(RoundedCornerShape(18.dp)).background(Color.Black.copy(alpha = 0.22f))
                        .clickable(enabled = bot.unlocked && !busy) { sounds.play(Sfx.Tap); onPick(bot.id) }
                        .padding(14.dp),
                    verticalAlignment = Alignment.CenterVertically,
                ) {
                    Box(contentAlignment = Alignment.BottomEnd) {
                        Portrait(botPortrait(bot.id), 64.dp, dim = !bot.unlocked)
                        if (!bot.unlocked) Icon(
                            Icons.Rounded.Lock, null, tint = Plof.Cream,
                            modifier = Modifier.size(24.dp).clip(CircleShape).background(Plof.FeltDeep).padding(4.dp),
                        )
                    }
                    Spacer(Modifier.width(12.dp))
                    Column(Modifier.weight(1f)) {
                        Text(bot.name, color = if (bot.unlocked) Plof.Cream else Plof.Cream.copy(alpha = 0.5f), style = MaterialTheme.typography.titleMedium)
                        Text(
                            if (bot.unlocked) stringResource(R.string.bot_level, bot.level) else stringResource(R.string.locked),
                            color = Plof.Gold, style = MaterialTheme.typography.labelMedium,
                        )
                        Text(
                            stringResource(botBlurb(bot.id)), color = Plof.Cream.copy(alpha = if (bot.unlocked) 0.75f else 0.4f),
                            style = MaterialTheme.typography.bodySmall,
                        )
                    }
                    if (bot.wins + bot.losses > 0) {
                        Text(stringResource(R.string.bot_record, bot.wins, bot.losses), color = Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.labelMedium)
                    }
                }
            }
        }
    }
}

@Composable
private fun FriendForm(busy: Boolean, onSend: (String) -> Unit) {
    var nick by remember { mutableStateOf("") }
    Column {
        OutlinedTextField(
            nick, { nick = it.take(16) }, singleLine = true,
            label = { Text(stringResource(R.string.friend_nickname)) },
            colors = OutlinedTextFieldDefaults.colors(
                focusedTextColor = Plof.Cream, unfocusedTextColor = Plof.Cream, cursorColor = Plof.Gold,
                focusedBorderColor = Plof.Gold, unfocusedBorderColor = Plof.Cream.copy(alpha = 0.4f),
                focusedLabelColor = Plof.Gold, unfocusedLabelColor = Plof.Cream.copy(alpha = 0.6f),
            ),
            modifier = Modifier.fillMaxWidth(),
        )
        Spacer(Modifier.height(16.dp))
        PlofButton(stringResource(R.string.send_invite), { onSend(nick.trim()) }, enabled = !busy && nick.trim().length >= 3)
    }
}

@Composable
private fun RubiesForm(busy: Boolean, onStart: (Long) -> Unit) {
    val stakes = listOf(50L, 100L, 250L, 500L)
    var stake by remember { mutableStateOf(100L) }
    val sounds = LocalSounds.current
    Column {
        Panel { Text(stringResource(R.string.rubies_rules), color = Plof.Cream.copy(alpha = 0.85f), style = MaterialTheme.typography.bodyMedium) }
        Spacer(Modifier.height(14.dp))
        Text(stringResource(R.string.stake), color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.titleMedium)
        Spacer(Modifier.height(8.dp))
        Row(horizontalArrangement = Arrangement.spacedBy(10.dp)) {
            for (s in stakes) {
                val sel = s == stake
                Column(
                    Modifier.weight(1f).clip(RoundedCornerShape(16.dp))
                        .background(if (sel) Plof.Ruby else Color.Black.copy(alpha = 0.22f))
                        .border(2.dp, if (sel) Color.White.copy(alpha = 0.6f) else Color.Transparent, RoundedCornerShape(16.dp))
                        .clickable { sounds.play(Sfx.Tap); stake = s }
                        .padding(vertical = 12.dp),
                    horizontalAlignment = Alignment.CenterHorizontally,
                ) {
                    Icon(Icons.Rounded.Diamond, null, tint = if (sel) Color.White else Plof.Ruby, modifier = Modifier.size(20.dp))
                    Text("$s", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 18.sp, color = Plof.Cream)
                }
            }
        }
        Spacer(Modifier.height(16.dp))
        PlofButton(stringResource(R.string.start), { onStart(stake) }, enabled = !busy)
    }
}

// ------------------------------------------------------------------ dettaglio

@Composable
fun MatchScreen(
    api: PlofApi,
    id: String,
    onBack: () -> Unit,
    onRecap: (matchId: String, round: Int) -> Unit,
    onPlay: (matchId: String, round: Int, lang: String) -> Unit,
) {
    var confirmCancel by remember { mutableStateOf(false) }
    var match by remember { mutableStateOf<MatchDto?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }
    var busy by remember { mutableStateOf(false) }
    val scope = rememberCoroutineScope()
    val sounds = LocalSounds.current
    LaunchedEffect(attempt) {
        error = null
        runCatching { api.match(id) }.onSuccess {
            if (match == null && it.result == "win") sounds.play(Sfx.Result)
            match = it
        }.onFailure { error = it.code() }
    }
    val m = match
    if (confirmCancel && m != null) {
        AlertDialog(
            onDismissRequest = { confirmCancel = false },
            containerColor = Plof.FeltDark, titleContentColor = Plof.Cream, textContentColor = Plof.Cream.copy(alpha = 0.85f),
            title = { Text(stringResource(if (m.opponent == null) R.string.cancel_search else R.string.cancel_invite)) },
            text = {
                Text(
                    if (m.stake > 0) stringResource(R.string.cancel_confirm_stake, m.stake)
                    else stringResource(R.string.cancel_confirm),
                )
            },
            confirmButton = {
                TextButton({
                    confirmCancel = false
                    busy = true
                    scope.launch {
                        runCatching { api.cancelMatch(m.id) }.onSuccess { onBack() }.onFailure { error = it.code() }
                        busy = false
                    }
                }) { Text(stringResource(R.string.cancel_yes), color = Plof.Ruby) }
            },
            dismissButton = { TextButton({ confirmCancel = false }) { Text(stringResource(R.string.cancel_no), color = Plof.Cream) } },
        )
    }
    PlofScreen(m?.opponent?.nickname ?: stringResource(R.string.my_matches), onBack) {
        when {
            error != null && m == null -> ErrorRetry(error) { attempt++ }
            m == null -> Loading()
            else -> Column(Modifier.verticalScroll(rememberScrollState())) {
                Scoreboard(m)
                Spacer(Modifier.height(14.dp))
                Panel(padding = 12.dp) {
                    for (r in m.rounds) {
                        RoundLine(r.round, r.youPlayed, r.opponentPlayed, r.yourScore, r.opponentScore) { onRecap(m.id, r.round) }
                    }
                }
                if (m.rounds.any { it.youPlayed && it.opponentPlayed }) {
                    Text(
                        stringResource(R.string.tap_round_hint), color = Plof.Cream.copy(alpha = 0.55f), style = MaterialTheme.typography.labelMedium,
                        textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth().padding(top = 6.dp),
                    )
                }
                Spacer(Modifier.height(18.dp))
                if (error != null) {
                    Text(errorText(error), color = Plof.Invalid, style = MaterialTheme.typography.bodyMedium, modifier = Modifier.padding(bottom = 10.dp))
                }
                if (m.invited) {
                    Row(horizontalArrangement = Arrangement.spacedBy(12.dp)) {
                        PlofButton(stringResource(R.string.decline), {
                            busy = true
                            scope.launch { runCatching { api.decline(m.id) }.onSuccess { onBack() }.onFailure { error = it.code() }; busy = false }
                        }, color = Plof.FeltLight, edge = Plof.FeltDeep, enabled = !busy, modifier = Modifier.weight(1f))
                        PlofButton(stringResource(R.string.accept), {
                            busy = true
                            scope.launch { runCatching { api.accept(m.id) }.onSuccess { match = it }.onFailure { error = it.code() }; busy = false }
                        }, enabled = !busy, modifier = Modifier.weight(1f))
                    }
                    Spacer(Modifier.height(12.dp))
                }
                // ricerca dell'avversario (o invito) ancora aperta: si può annullare
                if (m.status == "pending" && !m.invited) {
                    Panel {
                        Text(
                            stringResource(if (m.opponent == null) R.string.searching_hint else R.string.invite_pending_hint),
                            color = Plof.Cream.copy(alpha = 0.85f), style = MaterialTheme.typography.bodyMedium,
                        )
                        Spacer(Modifier.height(10.dp))
                        PlofButton(
                            stringResource(if (m.opponent == null) R.string.cancel_search else R.string.cancel_invite),
                            { confirmCancel = true }, color = Plof.FeltLight, edge = Plof.FeltDeep, enabled = !busy,
                        )
                    }
                    Spacer(Modifier.height(12.dp))
                }
                val next = m.nextRound
                if (m.yourTurn && next != null) {
                    PlofButton(stringResource(R.string.play_round, next), { onPlay(m.id, next, m.lang) }, enabled = !busy)
                    m.dueAt?.let {
                        Text(
                            stringResource(R.string.due_in, untilText(it)), color = Plof.Cream.copy(alpha = 0.7f),
                            style = MaterialTheme.typography.bodySmall, textAlign = TextAlign.Center,
                            modifier = Modifier.fillMaxWidth().padding(top = 8.dp),
                        )
                    }
                }
            }
        }
    }
}

@Composable
private fun Scoreboard(m: MatchDto) {
    val look = LocalLook.current
    Panel {
        Row(verticalAlignment = Alignment.CenterVertically) {
            Column(Modifier.weight(1f), horizontalAlignment = Alignment.CenterHorizontally) {
                Portrait(m.you.avatarId ?: look.avatar, 64.dp, frame = look.frame)
                Spacer(Modifier.height(6.dp))
                Text(m.you.nickname, color = Plof.Cream, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis)
                Text(stringResource(R.string.you), color = Plof.Gold, style = MaterialTheme.typography.labelMedium)
            }
            Text(
                "${m.roundsWon} – ${m.roundsLost}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 40.sp, color = Plof.Gold,
                modifier = Modifier.padding(horizontal = 12.dp),
            )
            Column(Modifier.weight(1f), horizontalAlignment = Alignment.CenterHorizontally) {
                OpponentPortrait(m, 64.dp)
                Spacer(Modifier.height(6.dp))
                Text(
                    m.opponent?.nickname ?: stringResource(R.string.searching), color = Plof.Cream,
                    style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis,
                )
                Icon(modeIcon(m.mode), null, tint = modeColor(m.mode), modifier = Modifier.size(18.dp))
            }
        }
        Spacer(Modifier.height(8.dp))
        val res = m.result
        Text(
            statusText(m) + (m.rubies?.takeIf { res != null && it != 0L }?.let { " · " + stringResource(R.string.rubies_won, it) } ?: ""),
            color = when (res) {
                "win" -> Plof.Valid
                "loss" -> Plof.Invalid
                else -> if (m.yourTurn) Plof.Gold else Plof.Cream.copy(alpha = 0.8f)
            },
            style = MaterialTheme.typography.titleMedium, textAlign = TextAlign.Center, modifier = Modifier.fillMaxWidth(),
        )
    }
}

@Composable
private fun RoundLine(n: Int, youPlayed: Boolean, oppPlayed: Boolean, you: Int?, opp: Int?, onOpen: () -> Unit) {
    val sounds = LocalSounds.current
    val both = youPlayed && oppPlayed
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(12.dp))
            .clickable(enabled = both) { sounds.play(Sfx.Tap); onOpen() }
            .padding(vertical = 8.dp, horizontal = 6.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        ScoreCell(if (youPlayed) you else null, you != null && opp != null && you > opp, Modifier.weight(1f))
        Text(stringResource(R.string.round_n, n), color = Plof.Cream.copy(alpha = 0.7f), style = MaterialTheme.typography.labelLarge)
        ScoreCell(if (oppPlayed) opp else null, you != null && opp != null && opp > you, Modifier.weight(1f))
    }
}

@Composable
private fun ScoreCell(score: Int?, best: Boolean, modifier: Modifier) {
    Box(modifier, contentAlignment = Alignment.Center) {
        Text(
            score?.toString() ?: "—", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp,
            color = when {
                score == null -> Plof.Cream.copy(alpha = 0.35f)
                best -> Plof.Valid
                else -> Plof.Cream
            },
        )
    }
}

/** Ritratto dell'avversario: personaggio del bot, avatar del giocatore o "?" se si cerca ancora. */
@Composable
private fun OpponentPortrait(m: MatchDto, size: androidx.compose.ui.unit.Dp) {
    val o = m.opponent
    if (o == null) {
        Box(Modifier.size(size).clip(CircleShape).background(Color.Black.copy(alpha = 0.3f)), contentAlignment = Alignment.Center) {
            Text("?", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = (size.value * 0.5f).sp, color = Plof.Cream.copy(alpha = 0.7f))
        }
    } else {
        PlayerPortrait(o.avatarId, o.botId, size)
    }
}

/** Una riga di presentazione per ogni personaggio del computer. */
private fun botBlurb(id: String): Int = when (botPortrait(id)) {
    "bot-granny" -> R.string.bot_granny
    "bot-scientist" -> R.string.bot_scientist
    "bot-chess" -> R.string.bot_chess
    "bot-pirate" -> R.string.bot_pirate
    "bot-professor" -> R.string.bot_professor
    else -> R.string.bot_chick
}

// ------------------------------------------------------------------ resoconto di un round

/** Un round già giocato da tutti e due: la griglia, le parole di entrambi, la migliore sfuggita. */
@Composable
fun RoundRecapScreen(api: PlofApi, matchId: String, round: Int, onBack: () -> Unit, onHome: () -> Unit) {
    var recap by remember { mutableStateOf<MatchRecap?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }
    LaunchedEffect(attempt) {
        error = null
        runCatching { api.recap(matchId, round) }.onSuccess { recap = it }.onFailure { error = it.code() }
    }
    val r = recap
    if (r == null) {
        PlofScreen(stringResource(R.string.round_n, round), onBack) {
            if (error != null) ErrorRetry(error) { attempt++ } else Loading()
        }
        return
    }
    val me = r.you
    val opp = r.opponent
    FeltBackground {
        SummaryScreen(
            RoundResult(
                score = me.score, words = me.words, possibleWords = me.possibleWords, possiblePoints = me.possiblePoints,
                missed = me.missed.ifEmpty { listOfNotNull(me.bestMissed) }, grid = me.grid,
            ),
            values = emptyMap(),
            rival = Rival.Ready(opp.player?.nickname ?: "", opp.player?.avatarId, opp.player?.botId, opp.score, opp.words, top = false, grid = opp.grid),
            primary = stringResource(R.string.back_to_match), onPrimary = onBack, onHome = onHome,
            title = stringResource(R.string.round_n, round),
        )
    }
}
