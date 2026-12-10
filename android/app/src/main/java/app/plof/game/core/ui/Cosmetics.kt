package app.plof.game.core.ui

import androidx.compose.runtime.getValue
import androidx.compose.runtime.mutableStateOf
import androidx.compose.runtime.setValue
import androidx.compose.runtime.staticCompositionLocalOf
import androidx.compose.ui.graphics.Color
import app.plof.game.core.data.Settings
import app.plof.game.core.ui.theme.Plof

/**
 * Personalizzazioni estetiche (spec §7): l'aspetto di tessere, tavolo, scia, caduta ed effetto
 * delle parole. Il server dice cosa è equipaggiato; colori e animazioni li decide l'app, così
 * non serve scaricare nulla. Nessun oggetto cambia il gioco.
 */
data class TileSkin(val face: Color, val edge: Color, val ink: Color)

enum class DropStyle { Bounce, Fade, Feather }

enum class WordFx { Sparkle, Confetti, Fireworks, Gold }

data class Look(
    val tile: TileSkin = DefaultTile,
    val table: Color = Plof.FeltDeep,
    val trail: Color = Plof.Gold,
    val drop: DropStyle = DropStyle.Bounce,
    val fx: WordFx = WordFx.Sparkle,
    val avatar: String = "avatar-01",
    val frame: String? = null,
    val title: String? = null,
) {
    companion object {
        /** Aspetto a partire dagli oggetti equipaggiati (slot → id; null = predefinito). */
        fun of(equipped: Map<String, String?>) = Look(
            tile = equipped["tile"]?.let(::tileSkin) ?: DefaultTile,
            table = equipped["table"]?.let(::tableColor) ?: Plof.FeltDeep,
            trail = equipped["trail"]?.let(::trailColor) ?: Plof.Gold,
            drop = when (equipped["drop"]) {
                "drop-fade" -> DropStyle.Fade
                "drop-feather" -> DropStyle.Feather
                else -> DropStyle.Bounce
            },
            fx = when (equipped["effect"]) {
                "fx-confetti" -> WordFx.Confetti
                "fx-fireworks" -> WordFx.Fireworks
                "fx-level-30" -> WordFx.Gold
                else -> WordFx.Sparkle
            },
            avatar = equipped["avatar"] ?: "avatar-01",
            frame = equipped["frame"],
            title = equipped["title"],
        )
    }
}

val DefaultTile = TileSkin(Plof.Tile, Plof.TileEdge, Plof.Ink)

fun tileSkin(id: String): TileSkin? = when (id) {
    "tile-paper" -> TileSkin(Color(0xFFFBFAF4), Color(0xFFD4D2C6), Color(0xFF2B2B2B))
    "tile-wood" -> TileSkin(Color(0xFFDDA36A), Color(0xFF8C5A2B), Color(0xFF3B2412))
    "tile-pixel" -> TileSkin(Color(0xFFA6E36B), Color(0xFF3F8C2A), Color(0xFF102A0A))
    "tile-biscuit" -> TileSkin(Color(0xFFEDC07A), Color(0xFFB07A33), Color(0xFF5A3410))
    "tile-marble" -> TileSkin(Color(0xFFF2F2F6), Color(0xFF9EA3B5), Color(0xFF2A2D3E))
    "tile-neon" -> TileSkin(Color(0xFF2A2550), Color(0xFF0E0B26), Color(0xFF5CF2FF))
    "tile-glass" -> TileSkin(Color(0xFFCDEEFA), Color(0xFF6BAFD0), Color(0xFF0E3B52))
    "tile-gold" -> TileSkin(Color(0xFFFFD86B), Color(0xFFB8860B), Color(0xFF4A3400))
    "tile-level-10" -> TileSkin(Color(0xFFF9C9D2), Color(0xFFB0213A), Color(0xFF5A0F1D))
    "tile-level-50" -> TileSkin(Color(0xFFDDF4FF), Color(0xFF4F8FE0), Color(0xFF0A2E5C))
    else -> null
}

fun tableColor(id: String): Color? = when (id) {
    "table-chalkboard" -> Color(0xFF2C3A31)
    "table-beach" -> Color(0xFF7A5B33)
    "table-starry" -> Color(0xFF17133D)
    "table-level-20" -> Color(0xFF4A1E3F)
    else -> null
}

fun trailColor(id: String): Color? = when (id) {
    "trail-ink" -> Color(0xFF5B8CFF)
    "trail-stars" -> Color(0xFFFFF3A8)
    "trail-fire" -> Color(0xFFFF6A2B)
    "trail-level-15" -> Color(0xFF3DDC84)
    else -> null
}

/** Colore della rarità, per bordi e etichette del negozio. */
fun rarityColor(rarity: String): Color = when (rarity) {
    "rare" -> Color(0xFF4FA3FF)
    "epic" -> Color(0xFFB673F8)
    "legendary" -> Color(0xFFFFB627)
    else -> Color(0xFF9FB8B3)
}

/** Ciò che il giocatore ha equipaggiato, salvato sul telefono per averlo subito all'avvio. */
class LookStore(private val settings: Settings) {
    var look by mutableStateOf(Look.of(settings.equipped))
        private set

    fun update(equipped: Map<String, String?>) {
        settings.equipped = equipped
        look = Look.of(equipped)
    }
}

val LocalLook = staticCompositionLocalOf { Look() }
