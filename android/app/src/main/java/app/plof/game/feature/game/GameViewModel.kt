package app.plof.game.feature.game

import androidx.lifecycle.ViewModel
import androidx.lifecycle.ViewModelProvider
import androidx.lifecycle.viewModelScope
import app.plof.game.core.data.DictionaryStore
import app.plof.game.core.game.Board
import app.plof.game.core.game.WordList
import app.plof.game.core.network.ApiException
import app.plof.game.core.network.PlayView
import app.plof.game.core.network.PlofApi
import app.plof.game.core.network.RoundResult
import app.plof.game.core.network.WordIn
import kotlinx.coroutines.Job
import kotlinx.coroutines.delay
import kotlinx.coroutines.flow.MutableStateFlow
import kotlinx.coroutines.flow.StateFlow
import kotlinx.coroutines.flow.asStateFlow
import kotlinx.coroutines.flow.update
import kotlinx.coroutines.launch
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import android.util.Log
import java.time.OffsetDateTime

/** Che round si gioca: cambia solo come si avvia e dove si va alla fine. */
sealed interface GameKind {
    val lang: String

    data class Practice(override val lang: String) : GameKind
    data class Daily(override val lang: String) : GameKind
    data class MatchRound(val matchId: String, val round: Int, override val lang: String) : GameKind
}

enum class Phase { Loading, Building, Countdown, Linking, Finishing, Done, Error }

enum class Verdict { Pending, Valid, Duplicate, Invalid, TooShort }

/** Esito dell'ultima parola, per colorare il percorso e far partire gli effetti. */
data class Feedback(val id: Long, val word: String, val path: List<Int>, val verdict: Verdict, val points: Int = 0)

data class GameUi(
    val phase: Phase = Phase.Loading,
    val grid: List<String> = List(Board.CELLS) { "" },
    val values: Map<String, Int> = emptyMap(),
    val current: String? = null,
    val currentIndex: Int = 0,
    val preview: String? = null,
    /** Scadenza della tessera corrente, in millisecondi del telefono. */
    val deadline: Long = 0,
    /** Celle appena riempite → numero della posa, per l'animazione di caduta. */
    val drops: Map<Int, Long> = emptyMap(),
    val autoCells: Set<Int> = emptySet(),
    val linkStart: Long = 0,
    val linkEnd: Long = 0,
    val score: Int = 0,
    val found: List<Pair<String, Int>> = emptyList(),
    val feedback: Feedback? = null,
    val result: RoundResult? = null,
    val error: String? = null,
)

class GameViewModel(
    private val api: PlofApi,
    private val dictionaries: DictionaryStore,
    val kind: GameKind,
) : ViewModel() {
    private val lang = kind.lang
    private val _ui = MutableStateFlow(GameUi())
    val ui: StateFlow<GameUi> = _ui.asStateFlow()

    // parole dell'avversario (match) o del primo in classifica (sfida del giorno), per il riepilogo
    private val _rival = MutableStateFlow<Rival>(Rival.None)
    val rival: StateFlow<Rival> = _rival.asStateFlow()

    private var playId = ""
    private var offset = 0L // ora del server − ora del telefono
    private var placing = false
    private var dropSeq = 0L
    private var feedbackSeq = 0L
    private var linkStartServer = 0L
    private var timerJob: Job? = null

    // verdetto immediato con il dizionario sul telefono; il server conferma in coda, in ordine
    private var words: WordList? = dictionaries.cached(lang)
    private val sendLock = Mutex()
    private var unconfirmed = 0 // punti dati in anticipo e non ancora confermati dal server

    init {
        if (words == null) viewModelScope.launch { words = dictionaries.get(lang) }
        start()
    }

    fun start() {
        timerJob?.cancel()
        placing = false
        unconfirmed = 0
        _ui.value = GameUi()
        _rival.value = Rival.None
        viewModelScope.launch {
            runCatching {
                when (kind) {
                    is GameKind.Practice -> api.startPractice(lang)
                    is GameKind.Daily -> api.dailyStart(lang)
                    is GameKind.MatchRound -> api.matchRound(kind.matchId, kind.round)
                }
            }
                .onSuccess { playId = it.id; apply(it) }
                .onFailure(::fail)
        }
    }

    /** Dopo un errore: riprende il round già aperto (non ne apre un altro), altrimenti riparte. */
    fun retry() {
        if (playId.isEmpty()) return start()
        _ui.update { it.copy(phase = Phase.Finishing, error = null) }
        viewModelScope.launch {
            runCatching { api.play(playId) }
                .onSuccess { v ->
                    _ui.update { it.copy(phase = Phase.Building) } // apply decide la fase giusta
                    apply(v)
                }
                .onFailure(::fail)
        }
    }

    // ------------------------------------------------------------------ costruzione

    fun tapColumn(col: Int) {
        val s = _ui.value
        if (s.phase != Phase.Building || placing || s.current == null) return
        val cell = Board.dropCell(s.grid, col) ?: return
        placing = true
        timerJob?.cancel()
        val index = s.currentIndex
        // la tessera cade subito; il server conferma (la cella è deterministica)
        _ui.update {
            it.copy(
                grid = it.grid.toMutableList().also { g -> g[cell] = s.current },
                drops = it.drops + (cell to ++dropSeq),
                current = it.preview, currentIndex = index + 1, preview = null, deadline = 0,
            )
        }
        viewModelScope.launch {
            runCatching { api.place(playId, index, col) }
                .onSuccess(::apply)
                .onFailure { e -> if (e is ApiException) resync() else fail(e) }
            placing = false
        }
    }

    private fun placeAuto(index: Int) {
        if (placing || _ui.value.phase != Phase.Building) return
        placing = true
        viewModelScope.launch {
            runCatching { api.placeAuto(playId, index) }
                .onSuccess(::apply)
                .onFailure { e -> if (e is ApiException) resync() else fail(e) }
            placing = false
        }
    }

    private suspend fun resync() {
        runCatching { api.play(playId) }.onSuccess(::apply).onFailure(::fail)
    }

    // ------------------------------------------------------------------ unione

    fun submit(path: List<Int>) {
        val s = _ui.value
        if (s.phase != Phase.Linking || path.isEmpty()) return
        val word = Board.word(s.grid, path)
        if (Board.letters(s.grid, path) < Board.MIN_LETTERS) {
            _ui.update { it.copy(feedback = Feedback(++feedbackSeq, word, path, Verdict.TooShort)) }
            return
        }
        val id = ++feedbackSeq
        val list = words
        val local = when {
            list == null -> Verdict.Pending
            s.found.any { it.first == word } -> Verdict.Duplicate
            word in list -> Verdict.Valid
            else -> Verdict.Invalid
        }
        val localPts = if (local == Verdict.Valid) Board.points(s.grid, path, s.values) else 0
        if (local == Verdict.Valid) unconfirmed += localPts
        _ui.update {
            it.copy(
                feedback = Feedback(id, word, path, local, localPts),
                found = if (local == Verdict.Valid) listOf(word to localPts) + it.found else it.found,
                score = it.score + localPts,
            )
        }
        val tMs = (now() + offset - linkStartServer).coerceAtLeast(0).toInt()
        viewModelScope.launch {
            sendLock.withLock {
                runCatching { api.submit(playId, listOf(WordIn(word, path, tMs))) }
                    .onSuccess { out ->
                        if (local == Verdict.Valid) unconfirmed -= localPts
                        val r = out.results.firstOrNull() ?: return@onSuccess
                        val verdict = when (r.verdict) {
                            "valid" -> Verdict.Valid
                            "duplicate" -> Verdict.Duplicate
                            else -> Verdict.Invalid
                        }
                        _ui.update {
                            var found = it.found
                            if (local == Verdict.Valid) found = found.filterNot { f -> f.first == word }
                            if (verdict == Verdict.Valid) found = listOf(r.word to r.points) + found.filterNot { f -> f.first == r.word }
                            // l'esito mostrato cambia solo se il server non è d'accordo
                            val fb = it.feedback
                            val fix = fb?.id == id && (fb.verdict != verdict || fb.points != r.points)
                            it.copy(
                                score = out.play.score + unconfirmed,
                                found = if (verdict == Verdict.Valid || local == Verdict.Valid) found else it.found,
                                feedback = if (fix) Feedback(id, r.word, path, verdict, r.points) else fb,
                            )
                        }
                    }
                    .onFailure { e ->
                        if (local == Verdict.Valid) unconfirmed -= localPts
                        if (e is ApiException && e.code == "ROUND_OVER") finish() else fail(e)
                    }
            }
        }
    }

    fun finish() {
        val s = _ui.value
        if (s.phase != Phase.Linking && s.phase != Phase.Countdown) return
        timerJob?.cancel()
        _ui.update { it.copy(phase = Phase.Finishing) }
        viewModelScope.launch {
            // prima arrivano le parole ancora in coda, poi la chiusura
            runCatching { sendLock.withLock { api.finish(playId) } }
                .onSuccess { r ->
                    _ui.update { it.copy(phase = Phase.Done, result = r, score = r.score) }
                    loadRival()
                }
                .onFailure(::fail)
        }
    }

    private fun loadRival() {
        when (kind) {
            is GameKind.Practice -> return
            is GameKind.Daily -> {
                _rival.value = Rival.Loading
                viewModelScope.launch {
                    _rival.value = runCatching { api.vsTop(lang) }.map { v ->
                        if (v.same) Rival.YouAreFirst
                        else Rival.Ready(v.top.nickname ?: "", v.top.avatarId, null, v.top.score, v.top.words, top = true, grid = v.top.grid)
                    }.getOrElse { Rival.None }
                }
            }
            is GameKind.MatchRound -> {
                _rival.value = Rival.Loading
                viewModelScope.launch {
                    // contro il computer la risposta arriva subito dopo: si riprova un paio di volte
                    repeat(3) { attempt ->
                        val r = runCatching { api.recap(kind.matchId, kind.round) }
                        r.onSuccess { rc ->
                            val p = rc.opponent.player
                            _rival.value = Rival.Ready(p?.nickname ?: "", p?.avatarId, p?.botId, rc.opponent.score, rc.opponent.words, top = false, grid = rc.opponent.grid)
                            return@launch
                        }
                        val code = (r.exceptionOrNull() as? ApiException)?.code
                        if (code != "RECAP_UNAVAILABLE") { _rival.value = Rival.None; return@launch }
                        if (attempt < 2) delay(1500)
                    }
                    _rival.value = Rival.Waiting
                }
            }
        }
    }

    // ------------------------------------------------------------------ stato dal server

    private fun apply(v: PlayView) {
        offset = instant(v.serverTime) - now()
        val old = _ui.value
        val drops = old.drops.toMutableMap()
        for ((i, t) in v.grid.withIndex()) {
            if (t.isNotEmpty() && old.grid.getOrNull(i).isNullOrEmpty()) drops[i] = ++dropSeq
        }
        val auto = old.autoCells + v.placements.filter { it.auto }.map { it.cell }
        val phase = when (v.phase) {
            "building" -> Phase.Building
            "countdown" -> Phase.Countdown
            "linking" -> Phase.Linking
            else -> Phase.Finishing
        }
        v.linkStartsAt?.let { linkStartServer = instant(it) }
        _ui.update {
            it.copy(
                phase = phase,
                grid = v.grid,
                values = v.values ?: it.values,
                current = v.current?.tile,
                currentIndex = v.current?.index ?: Board.CELLS,
                preview = v.preview?.tile,
                deadline = v.deadline?.let(::local) ?: 0,
                drops = drops,
                autoCells = auto,
                linkStart = v.linkStartsAt?.let(::local) ?: 0,
                linkEnd = v.linkEndsAt?.let(::local) ?: 0,
                score = v.score + unconfirmed,
            )
        }
        schedule()
        if (phase == Phase.Finishing && old.phase != Phase.Finishing) {
            // il round è già chiuso sul server (es. ripreso dopo la scadenza)
            _ui.update { it.copy(phase = Phase.Linking) }
            finish()
        }
    }

    /** Un solo timer alla volta: posa automatica, inizio dell'unione o fine del tempo. */
    private fun schedule() {
        timerJob?.cancel()
        val s = _ui.value
        timerJob = viewModelScope.launch {
            when (s.phase) {
                Phase.Building -> if (s.deadline > 0) {
                    delay((s.deadline - now()).coerceAtLeast(0) + 120)
                    placeAuto(s.currentIndex)
                }
                Phase.Countdown -> {
                    delay((s.linkStart - now()).coerceAtLeast(0))
                    _ui.update { it.copy(phase = Phase.Linking) }
                    schedule()
                }
                Phase.Linking -> {
                    delay((s.linkEnd - now()).coerceAtLeast(0) + 200)
                    finish()
                }
                else -> Unit
            }
        }
    }

    private fun local(serverIso: String) = instant(serverIso) - offset

    private fun instant(iso: String) = OffsetDateTime.parse(iso).toInstant().toEpochMilli()

    private fun fail(e: Throwable) {
        Log.w("Plof", "round", e)
        timerJob?.cancel()
        val msg = if (e is ApiException) e.code else "NETWORK"
        _ui.update { it.copy(phase = Phase.Error, error = msg) }
    }

    private fun now() = System.currentTimeMillis()

    class Factory(private val api: PlofApi, private val dictionaries: DictionaryStore, private val kind: GameKind) : ViewModelProvider.Factory {
        @Suppress("UNCHECKED_CAST")
        override fun <T : ViewModel> create(modelClass: Class<T>): T = GameViewModel(api, dictionaries, kind) as T
    }
}
