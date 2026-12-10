package app.plof.game.feature.social

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Arrangement
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Column
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.runtime.LaunchedEffect
import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.remember
import androidx.compose.runtime.setValue
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextAlign
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.network.Board
import app.plof.game.core.network.BoardRow
import app.plof.game.core.network.PlofApi
import app.plof.game.core.ui.ErrorRetry
import app.plof.game.core.ui.Loading
import app.plof.game.core.ui.LocalLook
import app.plof.game.core.ui.PlofScreen
import app.plof.game.core.ui.Portrait
import app.plof.game.core.ui.RankBadge
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.TierChip
import app.plof.game.core.ui.code
import app.plof.game.core.ui.medalColor
import app.plof.game.core.ui.rankOf
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof
import kotlin.math.roundToInt

@Composable
fun LeaderboardScreen(api: PlofApi, lang: String, startTab: String, onBack: () -> Unit) {
    var tab by remember { mutableStateOf(startTab) }
    var scope by remember { mutableStateOf("all") }
    var board by remember { mutableStateOf<Board?>(null) }
    var error by remember { mutableStateOf<String?>(null) }
    var attempt by remember { mutableStateOf(0) }

    LaunchedEffect(tab, scope, attempt) {
        board = null
        error = null
        runCatching { if (tab == "daily") api.dailyBoard(lang, scope) else api.ratingBoard(lang, scope) }
            .onSuccess { board = it }
            .onFailure { error = it.code() }
    }

    PlofScreen(stringResource(R.string.leaderboards), onBack) {
        Segmented(listOf("daily" to stringResource(R.string.tab_daily), "rating" to stringResource(R.string.tab_rating)), tab, { tab = it })
        Spacer(Modifier.height(10.dp))
        Segmented(listOf("all" to stringResource(R.string.scope_all), "friends" to stringResource(R.string.scope_friends)), scope, { scope = it })
        Spacer(Modifier.height(12.dp))
        val b = board
        when {
            error != null -> ErrorRetry(error) { attempt++ }
            b == null -> Loading()
            else -> LazyColumn(Modifier.weight(1f), verticalArrangement = Arrangement.spacedBy(6.dp)) {
                item { MyPosition(b, tab) }
                if (b.rows.isEmpty()) {
                    item {
                        Text(
                            stringResource(R.string.board_empty), color = Plof.Cream.copy(alpha = 0.8f), textAlign = TextAlign.Center,
                            style = MaterialTheme.typography.bodyLarge, modifier = Modifier.fillMaxWidth().padding(24.dp),
                        )
                    }
                } else {
                    if (b.rows.size >= 3) item { Podium(b.rows.take(3), tab, b.me?.userId) }
                    val rest = if (b.rows.size >= 3) b.rows.drop(3) else b.rows
                    items(rest, key = { it.userId }) { r -> RowItem(r, tab, mine = r.userId == b.me?.userId) }
                }
                item { Spacer(Modifier.height(16.dp)) }
            }
        }
    }
}

private fun value(r: BoardRow, tab: String) = if (tab == "daily") (r.score ?: 0) else (r.rating ?: 0.0).roundToInt()

/** La propria posizione, in evidenza: "3° su 12 giocatori" e il punteggio. */
@Composable
private fun MyPosition(b: Board, tab: String) {
    val me = b.me
    val look = LocalLook.current
    Row(
        Modifier.fillMaxWidth().padding(bottom = 6.dp).clip(RoundedCornerShape(20.dp))
            .background(Brush.linearGradient(listOf(Plof.Gold.copy(alpha = 0.32f), Plof.Gold.copy(alpha = 0.12f))))
            .padding(14.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Portrait(me?.avatarId ?: look.avatar, 52.dp, frame = look.frame)
        Spacer(Modifier.width(12.dp))
        Column(Modifier.weight(1f)) {
            Text(stringResource(R.string.your_position), color = Plof.Cream.copy(alpha = 0.75f), style = MaterialTheme.typography.labelMedium)
            if (me != null) {
                Text(rankOf(me.rank, b.total), fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp, color = Plof.Cream)
            } else {
                Text(
                    stringResource(if (tab == "daily") R.string.not_ranked_daily else R.string.not_ranked_rating),
                    color = Plof.Cream, style = MaterialTheme.typography.bodyMedium,
                )
            }
        }
        if (me != null) {
            Column(horizontalAlignment = Alignment.End) {
                Text(
                    if (tab == "daily") stringResource(R.string.pts, value(me, tab)) else "${value(me, tab)}",
                    fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 22.sp, color = Plof.Gold,
                )
                if (tab == "rating") TierChip(me.tier)
            }
        }
    }
}

/** I primi tre sul podio: il primo al centro, più in alto. */
@Composable
private fun Podium(top: List<BoardRow>, tab: String, me: String?) {
    Row(
        Modifier.fillMaxWidth().padding(vertical = 6.dp),
        verticalAlignment = Alignment.Bottom,
        horizontalArrangement = Arrangement.spacedBy(8.dp),
    ) {
        for ((r, h) in listOf(top[1] to 70.dp, top[0] to 100.dp, top[2] to 52.dp)) {
            PodiumStep(r, h, tab, r.userId == me, Modifier.weight(1f))
        }
    }
}

@Composable
private fun PodiumStep(r: BoardRow, height: Dp, tab: String, mine: Boolean, modifier: Modifier) {
    val medal = medalColor(r.rank) ?: Plof.Cream
    Column(modifier, horizontalAlignment = Alignment.CenterHorizontally) {
        Portrait(r.avatarId, if (r.rank == 1) 64.dp else 52.dp)
        Spacer(Modifier.height(4.dp))
        Text(
            r.nickname, color = if (mine) Plof.Gold else Plof.Cream, style = MaterialTheme.typography.labelLarge,
            maxLines = 1, overflow = TextOverflow.Ellipsis,
        )
        Text(
            if (tab == "daily") stringResource(R.string.pts, value(r, tab)) else "${value(r, tab)}",
            color = Plof.Cream.copy(alpha = 0.8f), style = MaterialTheme.typography.labelMedium,
        )
        Spacer(Modifier.height(4.dp))
        Box(
            Modifier.fillMaxWidth().height(height).clip(RoundedCornerShape(topStart = 14.dp, topEnd = 14.dp))
                .background(Brush.verticalGradient(listOf(medal, medal.copy(alpha = 0.55f)))),
            contentAlignment = Alignment.TopCenter,
        ) {
            Text("${r.rank}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 28.sp, color = Plof.Ink, modifier = Modifier.padding(top = 6.dp))
        }
    }
}

@Composable
private fun RowItem(r: BoardRow, tab: String, mine: Boolean) {
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp))
            .background(if (mine) Plof.Gold.copy(alpha = 0.25f) else Color.Black.copy(alpha = 0.2f))
            .padding(horizontal = 12.dp, vertical = 8.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        RankBadge(r.rank)
        Spacer(Modifier.width(10.dp))
        Portrait(r.avatarId, 36.dp)
        Spacer(Modifier.width(10.dp))
        Text(
            if (mine) "${r.nickname} · ${stringResource(R.string.you)}" else r.nickname,
            color = Plof.Cream, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
        if (tab == "rating") {
            TierChip(r.tier)
            Spacer(Modifier.width(8.dp))
        }
        Text(
            if (tab == "daily") stringResource(R.string.pts, value(r, tab)) else "${value(r, tab)}",
            fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 18.sp, color = Plof.Gold,
        )
    }
}
