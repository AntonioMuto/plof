package app.plof.game.core.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.Typography
import androidx.compose.material3.darkColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import androidx.compose.ui.text.ExperimentalTextApi
import androidx.compose.ui.text.TextStyle
import androidx.compose.ui.text.font.Font
import androidx.compose.ui.text.font.FontFamily
import androidx.compose.ui.text.font.FontVariation
import androidx.compose.ui.text.font.FontWeight
import androidx.compose.ui.unit.sp
import app.plof.game.R

/** Colori del marchio (design/README.md). */
object Plof {
    val Felt = Color(0xFF0D4F4B)
    val FeltDark = Color(0xFF093B38)
    val FeltDeep = Color(0xFF062A28)
    val FeltLight = Color(0xFF15665F)
    val Tile = Color(0xFFFFF4DC)
    val TileShade = Color(0xFFF1DDB0)
    val TileEdge = Color(0xFFC9A970)
    val Ruby = Color(0xFFE5384F)
    val RubyDark = Color(0xFFB0213A)
    val Gold = Color(0xFFFFD166)
    val GoldDark = Color(0xFFE0A93B)
    val Ink = Color(0xFF1B1A2E)
    val Cream = Color(0xFFFFF4DC)
    val Valid = Color(0xFF3DDC84)
    val Duplicate = Color(0xFFFFD166)
    val Invalid = Color(0xFFFF5A6E)
}

@OptIn(ExperimentalTextApi::class)
private fun fredoka(weight: Int) = Font(
    R.font.fredoka, FontWeight(weight),
    variationSettings = FontVariation.Settings(FontVariation.weight(weight)),
)

@OptIn(ExperimentalTextApi::class)
private fun inter(weight: Int) = Font(
    R.font.inter, FontWeight(weight),
    variationSettings = FontVariation.Settings(FontVariation.weight(weight)),
)

/** Font tondo per tessere e titoli. */
val Fredoka = FontFamily(fredoka(500), fredoka(600), fredoka(700))

/** Font per i testi. */
val Inter = FontFamily(inter(400), inter(500), inter(600), inter(700))

private val typography = Typography(
    displayLarge = TextStyle(fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 64.sp),
    displayMedium = TextStyle(fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 44.sp),
    headlineMedium = TextStyle(fontFamily = Fredoka, fontWeight = FontWeight.Bold, fontSize = 28.sp),
    titleLarge = TextStyle(fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 22.sp),
    titleMedium = TextStyle(fontFamily = Fredoka, fontWeight = FontWeight.SemiBold, fontSize = 18.sp),
    bodyLarge = TextStyle(fontFamily = Inter, fontWeight = FontWeight.Normal, fontSize = 16.sp),
    bodyMedium = TextStyle(fontFamily = Inter, fontWeight = FontWeight.Normal, fontSize = 14.sp),
    labelLarge = TextStyle(fontFamily = Inter, fontWeight = FontWeight.SemiBold, fontSize = 15.sp),
    labelMedium = TextStyle(fontFamily = Inter, fontWeight = FontWeight.Medium, fontSize = 12.sp),
)

@Composable
fun PlofTheme(content: @Composable () -> Unit) {
    MaterialTheme(
        colorScheme = darkColorScheme(
            primary = Plof.Ruby,
            onPrimary = Color.White,
            secondary = Plof.Gold,
            onSecondary = Plof.Ink,
            background = Plof.FeltDark,
            onBackground = Plof.Cream,
            surface = Plof.Felt,
            onSurface = Plof.Cream,
            error = Plof.Invalid,
        ),
        typography = typography,
        content = content,
    )
}
