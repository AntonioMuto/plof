package app.plof.game.core.ui

import androidx.compose.foundation.background
import androidx.compose.foundation.border
import androidx.compose.foundation.layout.Box
import androidx.compose.foundation.layout.padding
import androidx.compose.foundation.layout.size
import androidx.compose.foundation.shape.CircleShape
import androidx.compose.foundation.shape.RoundedCornerShape
import androidx.compose.material3.Text
import androidx.compose.runtime.Composable
import androidx.compose.ui.Alignment
import androidx.compose.ui.Modifier
import androidx.compose.ui.draw.clip
import androidx.compose.ui.graphics.Brush
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.platform.LocalConfiguration
import androidx.compose.ui.res.pluralStringResource
import androidx.compose.ui.res.stringResource
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.Dp
import androidx.compose.ui.unit.dp
import androidx.compose.ui.unit.sp
import app.plof.game.R
import app.plof.game.core.ui.theme.Fredoka
import app.plof.game.core.ui.theme.Plof

/*
 * Posizioni in classifica scritte sempre allo stesso modo: "3°" / "3rd", e con il totale
 * "3° su 12 giocatori" / "3rd of 12 players". Medaglie d'oro, argento e bronzo per i primi tre.
 */

/** "1°" in italiano, "1st" in inglese. */
@Composable
fun ordinal(n: Int): String {
    val lang = LocalConfiguration.current.locales[0].language
    if (lang == "it") return "$n°"
    val suffix = if (n % 100 in 11..13) "th" else when (n % 10) {
        1 -> "st"
        2 -> "nd"
        3 -> "rd"
        else -> "th"
    }
    return "$n$suffix"
}

/** "3° su 12 giocatori"; senza totale noto, solo "3°". */
@Composable
fun rankOf(rank: Int, total: Int): String =
    if (total <= 0) ordinal(rank) else pluralStringResource(R.plurals.rank_of, total, ordinal(rank), total)

fun medalColor(rank: Int): Color? = when (rank) {
    1 -> Plof.Gold
    2 -> Color(0xFFD5DDE3)
    3 -> Color(0xFFDDA46E)
    else -> null
}

/** Numero della posizione su un disco: medaglia per i primi tre. */
@Composable
fun RankBadge(rank: Int, size: Dp = 34.dp) {
    val medal = medalColor(rank)
    Box(
        Modifier.size(size).clip(CircleShape)
            .background(if (medal != null) Brush.linearGradient(listOf(medal, medal.copy(alpha = 0.75f))) else Brush.linearGradient(listOf(Color.Black.copy(alpha = 0.28f), Color.Black.copy(alpha = 0.28f))))
            .border(if (medal != null) 2.dp else 0.dp, Color.White.copy(alpha = 0.5f), CircleShape),
        contentAlignment = Alignment.Center,
    ) {
        Text(
            "$rank", fontFamily = Fredoka, fontWeight = FontWeight.Bold,
            fontSize = (size.value * if (rank >= 100) 0.32f else 0.44f).sp,
            color = if (medal != null) Plof.Ink else Plof.Cream,
        )
    }
}

fun tierColor(tier: String?): Color = when (tier) {
    "silver" -> Color(0xFFC9D3DC)
    "gold" -> Plof.Gold
    "diamond" -> Color(0xFF7FD6FF)
    else -> Color(0xFFD08C5B)
}

@Composable
fun tierName(tier: String?): String = stringResource(
    when (tier) {
        "silver" -> R.string.tier_silver
        "gold" -> R.string.tier_gold
        "diamond" -> R.string.tier_diamond
        else -> R.string.tier_bronze
    },
)

/** Etichetta della fascia di rating (bronzo, argento, oro, diamante). */
@Composable
fun TierChip(tier: String?, modifier: Modifier = Modifier) {
    val c = tierColor(tier)
    Text(
        tierName(tier), fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 12.sp, color = Plof.Ink,
        modifier = modifier.clip(RoundedCornerShape(50)).background(c).padding(horizontal = 8.dp, vertical = 2.dp),
    )
}
