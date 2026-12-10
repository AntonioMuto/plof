package app.plof.game.core.ui

import androidx.compose.runtime.Composable
import androidx.compose.ui.res.stringResource
import app.plof.game.R
import kotlinx.serialization.json.JsonObject
import kotlinx.serialization.json.intOrNull
import kotlinx.serialization.json.jsonPrimitive

/** Nomi tradotti degli oggetti del negozio (l'id resta quello del server). */
private val itemNames = mapOf(
    "avatar-01" to R.string.item_avatar_01, "avatar-02" to R.string.item_avatar_02,
    "avatar-03" to R.string.item_avatar_03, "avatar-04" to R.string.item_avatar_04,
    "avatar-05" to R.string.item_avatar_05, "avatar-06" to R.string.item_avatar_06,
    "avatar-07" to R.string.item_avatar_07, "avatar-08" to R.string.item_avatar_08,
    "avatar-fox" to R.string.item_avatar_fox, "avatar-owl" to R.string.item_avatar_owl,
    "avatar-letter-z" to R.string.item_avatar_letter_z, "avatar-astronaut" to R.string.item_avatar_astronaut,
    "avatar-level-5" to R.string.item_avatar_level_5, "avatar-level-40" to R.string.item_avatar_level_40,
    "avatar-wordsmith" to R.string.item_avatar_wordsmith,
    "tile-paper" to R.string.item_tile_paper, "tile-wood" to R.string.item_tile_wood,
    "tile-pixel" to R.string.item_tile_pixel, "tile-biscuit" to R.string.item_tile_biscuit,
    "tile-marble" to R.string.item_tile_marble, "tile-neon" to R.string.item_tile_neon,
    "tile-glass" to R.string.item_tile_glass, "tile-gold" to R.string.item_tile_gold,
    "tile-level-10" to R.string.item_tile_level_10, "tile-level-50" to R.string.item_tile_level_50,
    "table-chalkboard" to R.string.item_table_chalkboard, "table-beach" to R.string.item_table_beach,
    "table-starry" to R.string.item_table_starry, "table-level-20" to R.string.item_table_level_20,
    "trail-ink" to R.string.item_trail_ink, "trail-stars" to R.string.item_trail_stars,
    "trail-fire" to R.string.item_trail_fire, "trail-level-15" to R.string.item_trail_level_15,
    "drop-fade" to R.string.item_drop_fade, "drop-feather" to R.string.item_drop_feather,
    "fx-confetti" to R.string.item_fx_confetti, "fx-fireworks" to R.string.item_fx_fireworks,
    "fx-level-30" to R.string.item_fx_level_30,
    "frame-silver" to R.string.item_frame_silver, "frame-gold" to R.string.item_frame_gold,
    "frame-daily-champion" to R.string.item_frame_daily_champion, "frame-level-25" to R.string.item_frame_level_25,
    "title-vowel-king" to R.string.item_title_vowel_king, "title-z-hunter" to R.string.item_title_z_hunter,
    "title-professor" to R.string.item_title_professor,
)

@Composable
fun itemName(id: String): String = itemNames[id]?.let { stringResource(it) } ?: id

@Composable
fun categoryName(category: String): String = stringResource(
    when (category) {
        "avatar" -> R.string.cat_avatar
        "tile" -> R.string.cat_tile
        "table" -> R.string.cat_table
        "trail" -> R.string.cat_trail
        "drop" -> R.string.cat_drop
        "effect" -> R.string.cat_effect
        "frame" -> R.string.cat_frame
        else -> R.string.cat_title
    },
)

@Composable
fun categoryHint(category: String): String = stringResource(
    when (category) {
        "avatar" -> R.string.cat_avatar_hint
        "tile" -> R.string.cat_tile_hint
        "table" -> R.string.cat_table_hint
        "trail" -> R.string.cat_trail_hint
        "drop" -> R.string.cat_drop_hint
        "effect" -> R.string.cat_effect_hint
        "frame" -> R.string.cat_frame_hint
        else -> R.string.cat_title_hint
    },
)

@Composable
fun rarityName(rarity: String): String = stringResource(
    when (rarity) {
        "rare" -> R.string.rarity_rare
        "epic" -> R.string.rarity_epic
        "legendary" -> R.string.rarity_legendary
        else -> R.string.rarity_common
    },
)

private val achievementNames = mapOf(
    "first-win" to R.string.ach_first_win, "win-10" to R.string.ach_win_10, "win-50" to R.string.ach_win_50,
    "word-8" to R.string.ach_word_8, "round-100" to R.string.ach_round_100, "vowels" to R.string.ach_vowels,
    "z-words" to R.string.ach_z_words, "daily-podium" to R.string.ach_daily_podium, "streak-7" to R.string.ach_streak_7,
    "bot-6" to R.string.ach_bot_6, "friends-5" to R.string.ach_friends_5,
)

@Composable
fun achievementName(id: String): String = achievementNames[id]?.let { stringResource(it) } ?: id

/** Come si ottiene un oggetto che non si compra: livello, obiettivo o sfida del giorno. */
@Composable
fun unlockText(rule: JsonObject?): String? {
    if (rule == null) return null
    rule["level"]?.jsonPrimitive?.intOrNull?.let { return stringResource(R.string.unlock_level, it) }
    rule["achievement"]?.jsonPrimitive?.content?.let { return stringResource(R.string.unlock_achievement, achievementName(it)) }
    if (rule.containsKey("daily")) return stringResource(R.string.unlock_daily)
    if (rule.containsKey("free")) return stringResource(R.string.unlock_free)
    return null
}
