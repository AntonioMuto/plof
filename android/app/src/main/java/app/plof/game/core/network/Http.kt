package app.plof.game.core.network

import kotlinx.serialization.json.Json
import okhttp3.Response

val PlofJson = Json {
    ignoreUnknownKeys = true
    explicitNulls = false
    coerceInputValues = true // null dal server → valore predefinito
    encodeDefaults = true
}

/** Errore restituito dal server: [code] è il codice stabile delle API (es. COLUMN_FULL). */
class ApiException(val status: Int, val code: String, message: String) : Exception("$status $code: $message")

fun Response.toApiException(): ApiException {
    val body = body?.string().orEmpty()
    val err = runCatching { PlofJson.decodeFromString(ApiError.serializer(), body) }.getOrNull()
    return ApiException(code, err?.code?.ifEmpty { null } ?: "HTTP_$code", err?.message ?: body.take(200))
}
