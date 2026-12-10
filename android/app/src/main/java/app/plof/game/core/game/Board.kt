package app.plof.game.core.game

import kotlin.math.abs

/**
 * Regole della griglia 5x5 condivise con il server (spec §3): la cella i sta alla riga i / 5
 * (0 = in alto) e colonna i % 5; una cella vuota è "".
 */
object Board {
    const val SIZE = 5
    const val CELLS = SIZE * SIZE
    const val MIN_LETTERS = 3

    fun row(cell: Int) = cell / SIZE
    fun col(cell: Int) = cell % SIZE
    fun cell(row: Int, col: Int) = row * SIZE + col

    /** Cella in cui cade una tessera nella colonna [col], o null se la colonna è piena. */
    fun dropCell(grid: List<String>, col: Int): Int? {
        for (row in SIZE - 1 downTo 0) {
            val c = cell(row, col)
            if (grid[c].isEmpty()) return c
        }
        return null
    }

    fun isColumnFull(grid: List<String>, col: Int) = grid[cell(0, col)].isNotEmpty()

    /** Celle adiacenti nelle 8 direzioni. */
    fun adjacent(a: Int, b: Int): Boolean =
        a != b && abs(row(a) - row(b)) <= 1 && abs(col(a) - col(b)) <= 1

    /** La parola scritta da un percorso (la tessera QU vale due lettere). */
    fun word(grid: List<String>, path: List<Int>): String = path.joinToString("") { grid[it] }

    /** Numero di lettere di un percorso: QU conta 2, come per il punteggio. */
    fun letters(grid: List<String>, path: List<Int>): Int = path.sumOf { grid[it].length }

    /**
     * Prossimo passo del dito sul percorso: aggiunge [cell] se è adiacente all'ultima e non già
     * usata, torna indietro di uno se è la penultima. Restituisce il percorso aggiornato.
     */
    fun step(grid: List<String>, path: List<Int>, cell: Int): List<Int> {
        if (grid[cell].isEmpty()) return path
        if (path.isEmpty()) return listOf(cell)
        if (cell == path.last()) return path
        if (path.size >= 2 && cell == path[path.size - 2]) return path.dropLast(1)
        if (cell in path || !adjacent(path.last(), cell)) return path
        return path + cell
    }

    /** Punti di una parola con i valori della lingua: somma + 5 per ogni lettera oltre la quarta. */
    fun points(grid: List<String>, path: List<Int>, values: Map<String, Int>): Int {
        val sum = path.sumOf { values[grid[it]] ?: 0 }
        return sum + 5 * maxOf(0, letters(grid, path) - 4)
    }
}
