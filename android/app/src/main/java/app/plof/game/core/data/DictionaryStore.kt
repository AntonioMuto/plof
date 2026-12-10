package app.plof.game.core.data

import android.content.Context
import app.plof.game.core.game.WordList
import app.plof.game.core.network.PlofApi
import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.sync.Mutex
import kotlinx.coroutines.sync.withLock
import kotlinx.coroutines.withContext
import java.io.File
import java.util.concurrent.ConcurrentHashMap

/**
 * Dizionari sul telefono, per dare subito il verdetto sulle parole. Si scaricano una volta e
 * restano nei file dell'app; a ogni avvio si chiede al server solo se sono cambiati (ETag).
 * Il server resta l'arbitro: se il suo verdetto è diverso, vince il suo.
 */
class DictionaryStore(context: Context, private val api: PlofApi) {
    private val dir = File(context.filesDir, "dict")
    private val loaded = ConcurrentHashMap<String, WordList>()
    private val checked = ConcurrentHashMap.newKeySet<String>()
    private val lock = Mutex()

    /** Il dizionario se è già in memoria, senza attese. */
    fun cached(lang: String): WordList? = loaded[lang]

    /** Il dizionario della lingua (dalla memoria, dal file o dal server); null se non disponibile. */
    suspend fun get(lang: String): WordList? = lock.withLock {
        if (lang in checked) loaded[lang]?.let { return it }
        withContext(Dispatchers.IO) {
            val file = File(dir, "$lang.txt")
            val tagFile = File(dir, "$lang.etag")
            if (loaded[lang] == null && file.exists()) {
                runCatching { loaded[lang] = WordList.parse(file.readBytes()) }
            }
            if (checked.add(lang)) {
                runCatching {
                    val etag = if (loaded[lang] != null && tagFile.exists()) tagFile.readText() else null
                    api.dictionary(lang, etag)?.let { (bytes, tag) ->
                        val list = WordList.parse(bytes)
                        dir.mkdirs()
                        val tmp = File(dir, "$lang.tmp")
                        tmp.writeBytes(bytes)
                        if (!tmp.renameTo(file)) { file.delete(); tmp.renameTo(file) }
                        if (tag != null) tagFile.writeText(tag) else tagFile.delete()
                        loaded[lang] = list
                    }
                }.onFailure { checked.remove(lang) } // si riprova alla prossima richiesta
            }
            loaded[lang]
        }
    }
}
