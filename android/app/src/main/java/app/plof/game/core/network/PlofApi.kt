package app.plof.game.core.network

import app.plof.game.core.data.Settings
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.runInterruptible
import kotlinx.serialization.DeserializationStrategy
import kotlinx.serialization.SerializationStrategy
import okhttp3.Authenticator
import okhttp3.MediaType.Companion.toMediaType
import okhttp3.OkHttpClient
import okhttp3.Request
import okhttp3.RequestBody.Companion.toRequestBody
import okhttp3.Response
import okhttp3.Route
import java.util.Locale
import java.util.concurrent.TimeUnit

/**
 * Client delle API di Plof!. Aggiunge il token a ogni richiesta e, se il server risponde 401,
 * rinnova la sessione (refresh token, o nuovo accesso di prova) e ripete la richiesta.
 */
class PlofApi(private val settings: Settings) {
    private val jsonType = "application/json; charset=utf-8".toMediaType()

    // senza autenticazione: accesso e rinnovo
    private val bare = OkHttpClient.Builder()
        .connectTimeout(8, TimeUnit.SECONDS)
        .readTimeout(15, TimeUnit.SECONDS)
        .build()

    private val client = bare.newBuilder()
        .addInterceptor { chain ->
            val req = chain.request()
            val token = settings.accessToken
            chain.proceed(if (token != null) req.newBuilder().header("Authorization", "Bearer $token").build() else req)
        }
        .authenticator(object : Authenticator {
            override fun authenticate(route: Route?, response: Response): Request? {
                if (response.priorResponse != null) return null // già ritentata una volta
                val sent = response.request.header("Authorization")?.removePrefix("Bearer ")
                val token = renewBlocking(sent) ?: return null
                return response.request.newBuilder().header("Authorization", "Bearer $token").build()
            }
        })
        .build()

    // ------------------------------------------------------------------ sessione

    /** Entra se serve e restituisce il profilo. */
    suspend fun ensureSession(): UserDto = runInterruptible(Dispatchers.IO) {
        if (settings.refreshToken == null) loginBlocking()
        executeBlocking(client, get("/v1/me"), UserDto.serializer())
    }

    @Synchronized
    private fun renewBlocking(sent: String?): String? {
        settings.accessToken?.let { if (it != sent) return it } // rinnovata nel frattempo da un'altra richiesta
        val refresh = settings.refreshToken
        if (refresh != null) {
            val ok = runCatching {
                save(executeBlocking(bare, post("/v1/auth/refresh", RefreshIn.serializer(), RefreshIn(refresh)), SessionDto.serializer()))
            }.isSuccess
            if (ok) return settings.accessToken
        }
        return runCatching { loginBlocking(); settings.accessToken }.getOrNull()
    }

    private fun loginBlocking() {
        val uiLang = settings.uiLang.ifEmpty { if (Locale.getDefault().language == "it") "it" else "en" }
        val s = executeBlocking(bare, post("/v1/auth/dev", DevLoginIn.serializer(), DevLoginIn(settings.testUserId, uiLang)), SessionDto.serializer())
        save(s)
    }

    private fun save(s: SessionDto) {
        settings.accessToken = s.accessToken
        settings.refreshToken = s.refreshToken
    }

    // ------------------------------------------------------------------ round

    suspend fun startPractice(lang: String): PlayView =
        call(post("/v1/practice", LangIn.serializer(), LangIn(lang)), PlayView.serializer())

    suspend fun play(id: String): PlayView = call(get("/v1/plays/$id"), PlayView.serializer())

    suspend fun place(id: String, index: Int, column: Int): PlayView =
        call(post("/v1/plays/$id/place", PlaceIn.serializer(), PlaceIn(index, column)), PlayView.serializer())

    suspend fun placeAuto(id: String, index: Int): PlayView =
        call(post("/v1/plays/$id/place", PlaceIn.serializer(), PlaceIn(index, auto = true)), PlayView.serializer())

    suspend fun submit(id: String, words: List<WordIn>): SubmitOut =
        call(post("/v1/plays/$id/words", WordsIn.serializer(), WordsIn(words)), SubmitOut.serializer())

    suspend fun finish(id: String): RoundResult =
        call(post<Unit>("/v1/plays/$id/finish", null, null), RoundResult.serializer())

    suspend fun daily(lang: String): DailyStatus = call(get("/v1/daily?lang=$lang"), DailyStatus.serializer())

    suspend fun dailyStart(lang: String): PlayView =
        call(post("/v1/daily/start", LangIn.serializer(), LangIn(lang)), PlayView.serializer())

    suspend fun matchRound(id: String, round: Int): PlayView =
        call(post<Unit>("/v1/matches/$id/rounds/$round/start", null, null), PlayView.serializer())

    // ------------------------------------------------------------------ profilo, bonus, classifiche

    suspend fun me(): UserDto = call(get("/v1/me"), UserDto.serializer())

    suspend fun setNickname(nickname: String): UserDto {
        val req = Request.Builder().url(settings.apiUrl + "/v1/me")
            .patch(PlofJson.encodeToString(NicknameIn.serializer(), NicknameIn(nickname)).toRequestBody(jsonType)).build()
        return call(req, UserDto.serializer())
    }

    suspend fun loginReward(): LoginReward = call(post<Unit>("/v1/rewards/login", null, null), LoginReward.serializer())

    suspend fun dailyBoard(lang: String, scope: String): Board =
        call(get("/v1/daily/today/leaderboard?lang=$lang&scope=$scope"), Board.serializer())

    suspend fun ratingBoard(lang: String, scope: String): Board =
        call(get("/v1/leaderboards/rating?lang=$lang&scope=$scope"), Board.serializer())

    // ------------------------------------------------------------------ match

    suspend fun matches(status: String): List<MatchDto> =
        call(get("/v1/matches?status=$status"), MatchesOut.serializer()).matches

    suspend fun match(id: String): MatchDto = call(get("/v1/matches/$id"), MatchDto.serializer())

    suspend fun createMatch(req: CreateMatchIn): MatchDto =
        call(post("/v1/matches", CreateMatchIn.serializer(), req), MatchDto.serializer())

    suspend fun accept(id: String): MatchDto = call(post<Unit>("/v1/matches/$id/accept", null, null), MatchDto.serializer())

    suspend fun decline(id: String) = noContent(post<Unit>("/v1/matches/$id/decline", null, null))

    private suspend fun noContent(req: Request) = runInterruptible(Dispatchers.IO) {
        client.newCall(req).execute().use { if (!it.isSuccessful) throw it.toApiException() }
    }

    /** Annulla la ricerca di un avversario (o l'invito non ancora accettato). */
    suspend fun cancelMatch(id: String) = noContent(post<Unit>("/v1/matches/$id/cancel", null, null))

    suspend fun recap(id: String, round: Int): MatchRecap = call(get("/v1/matches/$id/recap?round=$round"), MatchRecap.serializer())

    suspend fun bots(lang: String): List<BotDto> = call(get("/v1/bots?lang=$lang"), BotsOut.serializer()).bots

    suspend fun vsTop(lang: String): VsTop = call(get("/v1/daily/today/recap/vs-top?lang=$lang"), VsTop.serializer())

    // ------------------------------------------------------------------ negozio e profilo

    suspend fun catalog(): Catalog = call(get("/v1/shop/catalog"), Catalog.serializer())

    suspend fun buy(itemId: String): Purchase = call(post("/v1/shop/buy", BuyIn.serializer(), BuyIn(itemId)), Purchase.serializer())

    suspend fun inventory(): Inventory = call(get("/v1/me/inventory"), Inventory.serializer())

    /** [itemId] vuoto: torna al predefinito. */
    suspend fun equip(slot: String, itemId: String): Inventory =
        call(post("/v1/me/equip", EquipIn.serializer(), EquipIn(slot, itemId)), Inventory.serializer())

    suspend fun profile(userId: String): ProfileDto = call(get("/v1/users/$userId/profile"), ProfileDto.serializer())

    suspend fun progress(): ProgressDto = call(get("/v1/me/progress"), ProgressDto.serializer())

    /** Lingua dell'interfaccia: il server la usa per le notifiche. */
    suspend fun setUiLang(lang: String): UserDto {
        val req = Request.Builder().url(settings.apiUrl + "/v1/me")
            .patch(PlofJson.encodeToString(UiLangIn.serializer(), UiLangIn(lang)).toRequestBody(jsonType)).build()
        return call(req, UserDto.serializer())
    }

    // ------------------------------------------------------------------ dizionario

    // l'elenco delle parole pesa qualche MB: più tempo per leggerlo
    private val slow by lazy { client.newBuilder().readTimeout(90, TimeUnit.SECONDS).build() }

    /** Scarica l'elenco delle parole della lingua; null se quello con [etag] è ancora valido. */
    suspend fun dictionary(lang: String, etag: String?): Pair<ByteArray, String?>? = runInterruptible(Dispatchers.IO) {
        val req = Request.Builder().url(settings.apiUrl + "/v1/dict/$lang").get()
            .apply { if (etag != null) header("If-None-Match", etag) }
            .build()
        slow.newCall(req).execute().use { resp ->
            when {
                resp.code == 304 -> null
                !resp.isSuccessful -> throw resp.toApiException()
                else -> resp.body!!.bytes() to resp.header("ETag")
            }
        }
    }

    // ------------------------------------------------------------------ HTTP

    private fun get(path: String) = Request.Builder().url(settings.apiUrl + path).get().build()

    private fun <B> post(path: String, ser: SerializationStrategy<B>?, body: B?): Request {
        val text = if (ser != null && body != null) PlofJson.encodeToString(ser, body) else "{}"
        return Request.Builder().url(settings.apiUrl + path).post(text.toRequestBody(jsonType)).build()
    }

    private suspend fun <T> call(req: Request, de: DeserializationStrategy<T>): T =
        runInterruptible(Dispatchers.IO) { executeBlocking(client, req, de) }

    private fun <T> executeBlocking(c: OkHttpClient, req: Request, de: DeserializationStrategy<T>): T =
        c.newCall(req).execute().use { resp ->
            if (!resp.isSuccessful) throw resp.toApiException()
            PlofJson.decodeFromString(de, resp.body!!.string())
        }
}
