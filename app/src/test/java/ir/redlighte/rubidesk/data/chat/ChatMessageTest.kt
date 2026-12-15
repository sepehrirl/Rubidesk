package ir.redlighte.rubidesk.data.chat

import org.junit.Assert.assertEquals
import org.junit.Test

class ChatMessageTest {
    @Test
    fun appendsTrimmedOutgoingMessage() {
        val result = appendOutgoingMessage(emptyList(), "  سلام RubiDesk  ", "الان")
        assertEquals(1, result.size)
        assertEquals("سلام RubiDesk", result.single().text)
        assertEquals(true, result.single().isOutgoing)
    }

    @Test
    fun ignoresBlankDraft() {
        val original = listOf(ChatMessage("1", "سلام", false, "۱۲:۰۰"))
        val result = appendOutgoingMessage(original, "   ", "الان")
        assertEquals(original, result)
    }
}
