package app.plof.game.core.network

import kotlinx.serialization.SerialName
import kotlinx.serialization.Serializable

// Modelli delle API (backend/README.md). Solo i campi usati dall'app: gli altri si ignorano.

@Serializable
data class ApiError(val code: String = "", val message: String = "")

@Serializable
data class SessionDto(
    @SerialName("access_token") val accessToken: String,
    @SerialName("refresh_token") val refreshToken: String,
    val user: UserDto? = null,
)

@Serializable
data class UserDto(
    val id: String,
    val nickname: String,
    @SerialName("game_lang") val gameLang: String = "it",
    val level: Int = 1,
    val rubies: Long = 0,
)

@Serializable
data class TileDto(val index: Int, val tile: String)

@Serializable
data class PlacementDto(
    val index: Int,
    val column: Int,
    val cell: Int,
    val auto: Boolean = false,
)

@Serializable
data class PlayView(
    val id: String,
    val lang: String,
    val phase: String,
    val grid: List<String>,
    val placements: List<PlacementDto> = emptyList(),
    val current: TileDto? = null,
    val preview: TileDto? = null,
    val deadline: String? = null,
    @SerialName("link_starts_at") val linkStartsAt: String? = null,
    @SerialName("link_ends_at") val linkEndsAt: String? = null,
    val score: Int = 0,
    @SerialName("words_found") val wordsFound: Int = 0,
    val values: Map<String, Int>? = null,
    val late: Boolean = false,
    @SerialName("server_time") val serverTime: String,
)

@Serializable
data class WordIn(val word: String, val path: List<Int>, @SerialName("t_ms") val tMs: Int)

@Serializable
data class WordsIn(val words: List<WordIn>)

@Serializable
data class WordOut(
    val word: String,
    val verdict: String,
    val reason: String? = null,
    val points: Int = 0,
)

@Serializable
data class PlayBrief(
    val phase: String,
    val score: Int = 0,
    @SerialName("words_found") val wordsFound: Int = 0,
    @SerialName("link_ends_at") val linkEndsAt: String? = null,
    @SerialName("server_time") val serverTime: String,
)

@Serializable
data class SubmitOut(val results: List<WordOut>, val play: PlayBrief)

@Serializable
data class FoundWord(val word: String, val path: List<Int> = emptyList(), val points: Int = 0)

@Serializable
data class RoundResult(
    val score: Int,
    val words: List<FoundWord> = emptyList(),
    @SerialName("possible_words") val possibleWords: Int = 0,
    @SerialName("possible_points") val possiblePoints: Int = 0,
    val missed: List<FoundWord> = emptyList(),
    val grid: List<String> = emptyList(),
)

@Serializable
data class DevLoginIn(val name: String, @SerialName("ui_lang") val uiLang: String)

@Serializable
data class RefreshIn(@SerialName("refresh_token") val refreshToken: String)

@Serializable
data class LangIn(val lang: String)

@Serializable
data class PlaceIn(val index: Int, val column: Int = 0, val auto: Boolean = false)
