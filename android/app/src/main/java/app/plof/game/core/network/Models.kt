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
    val xp: Int = 0,
    val rubies: Long = 0,
)

@Serializable
data class NicknameIn(val nickname: String)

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

// ------------------------------------------------------------------ bonus, sfida giornaliera

@Serializable
data class LoginReward(val granted: Boolean = false, val amount: Long = 0, val rubies: Long = 0)

@Serializable
data class Streak(val current: Int = 0, val best: Int = 0)

@Serializable
data class DailyStatus(
    val day: String,
    val lang: String,
    val played: Boolean = false,
    @SerialName("in_progress") val inProgress: String? = null,
    val score: Int? = null,
    val rank: Int? = null,
    val participants: Int = 0,
    @SerialName("closes_at") val closesAt: String,
    val streak: Streak = Streak(),
)

/** Riga di una classifica: giornaliera (punti) o per rating. */
@Serializable
data class BoardRow(
    val rank: Int,
    @SerialName("user_id") val userId: String,
    val nickname: String,
    val score: Int? = null,
    @SerialName("longest_word") val longest: Int? = null,
    val prize: Long? = null,
    val rating: Double? = null,
    @SerialName("rating_dev") val ratingDev: Double? = null,
)

@Serializable
data class Board(
    val rows: List<BoardRow> = emptyList(),
    val me: BoardRow? = null,
    val closed: Boolean = false,
)

// ------------------------------------------------------------------ match

@Serializable
data class PlayerDto(
    val id: String,
    val nickname: String,
    @SerialName("bot_id") val botId: String? = null,
)

@Serializable
data class RoundDto(
    val round: Int,
    @SerialName("you_played") val youPlayed: Boolean = false,
    @SerialName("opponent_played") val opponentPlayed: Boolean = false,
    @SerialName("your_score") val yourScore: Int? = null,
    @SerialName("opponent_score") val opponentScore: Int? = null,
)

@Serializable
data class MatchDto(
    val id: String,
    val lang: String,
    val mode: String,
    val stake: Long = 0,
    val status: String,
    val you: PlayerDto,
    val opponent: PlayerDto? = null,
    val invited: Boolean = false,
    val rounds: List<RoundDto> = emptyList(),
    @SerialName("your_turn") val yourTurn: Boolean = false,
    @SerialName("next_round") val nextRound: Int? = null,
    @SerialName("due_at") val dueAt: String? = null,
    @SerialName("rounds_won") val roundsWon: Int = 0,
    @SerialName("rounds_lost") val roundsLost: Int = 0,
    val result: String? = null,
    val rubies: Long? = null,
)

@Serializable
data class MatchesOut(val matches: List<MatchDto> = emptyList())

@Serializable
data class CreateMatchIn(
    val lang: String,
    val mode: String,
    @SerialName("opponent_nickname") val opponentNickname: String? = null,
    val stake: Long? = null,
    @SerialName("bot_id") val botId: String? = null,
)

@Serializable
data class BotDto(
    val id: String,
    val name: String,
    val level: Int,
    val unlocked: Boolean = true,
    val wins: Int = 0,
    val losses: Int = 0,
)

@Serializable
data class BotsOut(val bots: List<BotDto> = emptyList())
