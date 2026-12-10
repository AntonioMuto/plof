package app.plof.game.feature.social

import androidx.compose.foundation.background
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.Row
import androidx.compose.foundation.layout.Spacer
import androidx.compose.foundation.layout.fillMaxWidth
import androidx.compose.foundation.layout.height
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.layout.width
import androidx.compose.foundation.lazy.LazyColumn
import androidx.compose.foundation.lazy.items
import androidx.compose.foundation.shape.CircleShape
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
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.text.style.TextOverflow
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.network.Board
import app.plof.game.core.network.BoardRow
import app.plof.game.core.network.PlofApi
import app.plof.game.core.ui.ErrorRetry
import app.plof.game.core.ui.Loading
import app.plof.game.core.ui.PlofScreen
import app.plof.game.core.ui.Segmented
import app.plof.game.core.ui.code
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
            b.rows.isEmpty() -> Text(
                stringResource(R.string.board_empty), color = Plof.Cream.copy(alpha = 0.8f),
                style = MaterialTheme.typography.bodyLarge, modifier = Modifier.padding(24.dp),
            )
            else -> {
                val me = b.me
                // la propria riga resta visibile in cima anche se non è nella pagina
                if (me != null && b.rows.none { it.userId == me.userId }) {
                    RowItem(me, tab, mine = true)
                    Spacer(Modifier.height(8.dp))
                }
                LazyColumn(Modifier.weight(1f)) {
                    items(b.rows, key = { it.userId }) { r ->
                        RowItem(r, tab, mine = r.userId == me?.userId)
                        Spacer(Modifier.height(6.dp))
                    }
                }
            }
        }
    }
}

@Composable
private fun RowItem(r: BoardRow, tab: String, mine: Boolean) {
    val medal = when (r.rank) {
        1 -> Plof.Gold
        2 -> Color(0xFFCFD8DC)
        3 -> Color(0xFFD7A26B)
        else -> null
    }
    Row(
        Modifier.fillMaxWidth().clip(RoundedCornerShape(16.dp))
            .background(if (mine) Plof.Gold.copy(alpha = 0.25f) else Color.Black.copy(alpha = 0.2f))
            .padding(horizontal = 14.dp, vertical = 10.dp),
        verticalAlignment = Alignment.CenterVertically,
    ) {
        Box(
            Modifier.size(34.dp).clip(CircleShape).background(medal ?: Color.Black.copy(alpha = 0.25f)),
            contentAlignment = Alignment.Center,
        ) {
            Text("${r.rank}", fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 15.sp, color = if (medal != null) Plof.Ink else Plof.Cream)
        }
        Spacer(Modifier.width(12.dp))
        Text(
            if (mine) "${r.nickname} · ${stringResource(R.string.you)}" else r.nickname,
            color = Plof.Cream, style = MaterialTheme.typography.titleMedium, maxLines = 1, overflow = TextOverflow.Ellipsis,
            modifier = Modifier.weight(1f),
        )
        val value = if (tab == "daily") stringResource(R.string.pts, r.score ?: 0) else "${(r.rating ?: 0.0).roundToInt()}"
        Text(value, fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 18.sp, color = Plof.Gold)
    }
}
