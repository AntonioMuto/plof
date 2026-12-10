package app.plof.game

import app.plof.game.core.game.Board
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test

class BoardTest {
    private fun empty() = MutableList(Board.CELLS) { "" }

    @Test
    fun dropFallsToLowestFreeCell() {
        val g = empty()
        assertEquals(22, Board.dropCell(g, 2))
        g[22] = "A"
        assertEquals(17, Board.dropCell(g, 2))
        for (r in 0..4) g[Board.cell(r, 0)] = "E"
        assertNull(Board.dropCell(g, 0))
        assertTrue(Board.isColumnFull(g, 0))
        assertFalse(Board.isColumnFull(g, 1))
    }

    @Test
    fun adjacencyInEightDirections() {
        assertTrue(Board.adjacent(12, 6))
        assertTrue(Board.adjacent(12, 18))
        assertTrue(Board.adjacent(12, 13))
        assertFalse(Board.adjacent(4, 5)) // fine riga e inizio della successiva
        assertFalse(Board.adjacent(12, 12))
        assertFalse(Board.adjacent(0, 2))
    }

    @Test
    fun pathStepsAndBacktracks() {
        val g = MutableList(Board.CELLS) { "A" }
        var p = Board.step(g, emptyList(), 0)
        p = Board.step(g, p, 1)
        p = Board.step(g, p, 7) // diagonale
        assertEquals(listOf(0, 1, 7), p)
        assertEquals(listOf(0, 1, 7), Board.step(g, p, 9)) // non adiacente
        assertEquals(listOf(0, 1, 7), Board.step(g, p, 0)) // già usata
        assertEquals(listOf(0, 1), Board.step(g, p, 1)) // indietro di uno
    }

    @Test
    fun wordsAndPointsCountQuAsTwoLetters() {
        val g = empty()
        g[20] = "QU"; g[21] = "A"; g[22] = "D"; g[23] = "R"; g[24] = "O"
        val path = listOf(20, 21, 22, 23, 24)
        assertEquals("QUADRO", Board.word(g, path))
        assertEquals(6, Board.letters(g, path))
        val values = mapOf("QU" to 8, "A" to 1, "D" to 5, "R" to 2, "O" to 1)
        assertEquals(8 + 1 + 5 + 2 + 1 + 10, Board.points(g, path, values))
    }
}
