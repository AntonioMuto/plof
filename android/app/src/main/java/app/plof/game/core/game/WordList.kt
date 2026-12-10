package app.plof.game.core.game

/**
 * Elenco di parole ordinato (A-Z, una per riga, come lo invia il server) tenuto in un unico
 * array di byte: con ~700.000 parole occupa una decina di MB e la ricerca binaria impiega
 * pochi microsecondi, così il verdetto su una parola arriva senza aspettare la rete.
 */
class WordList private constructor(private val data: ByteArray, private val starts: IntArray) {
    val size: Int get() = starts.size - 1

    operator fun contains(word: String): Boolean {
        var lo = 0
        var hi = size - 1
        while (lo <= hi) {
            val mid = (lo + hi) ushr 1
            val c = compare(mid, word)
            when {
                c < 0 -> lo = mid + 1
                c > 0 -> hi = mid - 1
                else -> return true
            }
        }
        return false
    }

    private fun compare(i: Int, w: String): Int {
        val s = starts[i]
        val n = starts[i + 1] - 1 - s // senza il ritorno a capo
        val m = minOf(n, w.length)
        for (k in 0 until m) {
            val d = (data[s + k].toInt() and 0xFF) - w[k].code
            if (d != 0) return d
        }
        return n - w.length
    }

    companion object {
        fun parse(bytes: ByteArray): WordList {
            val data = if (bytes.isNotEmpty() && bytes.last() != '\n'.code.toByte()) bytes + '\n'.code.toByte() else bytes
            var lines = 0
            for (b in data) if (b == '\n'.code.toByte()) lines++
            val starts = IntArray(lines + 1)
            var k = 1
            for ((j, b) in data.withIndex()) if (b == '\n'.code.toByte()) starts[k++] = j + 1
            return WordList(data, starts)
        }
    }
}
