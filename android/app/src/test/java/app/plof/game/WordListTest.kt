package app.plof.game

import app.plof.game.core.game.WordList
import org.junit.Assert.assertEquals
import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class WordListTest {
    private val list = WordList.parse("APE\nCANE\nCASA\nCASALE\nQUOTA\n".toByteArray())

    @Test
    fun findsWords() {
        assertEquals(5, list.size)
        for (w in listOf("APE", "CANE", "CASA", "CASALE", "QUOTA")) assertTrue(w, w in list)
    }

    @Test
    fun rejectsOthers() {
        for (w in listOf("", "AP", "APEX", "CAS", "CASAL", "CASALEX", "ZZZ", "AAA", "casa")) assertFalse(w, w in list)
    }

    @Test
    fun withoutTrailingNewline() {
        val l = WordList.parse("ALFA\nBETA".toByteArray())
        assertTrue("BETA" in l)
        assertEquals(2, l.size)
    }

    @Test
    fun empty() {
        assertFalse("CASA" in WordList.parse(ByteArray(0)))
    }
}
