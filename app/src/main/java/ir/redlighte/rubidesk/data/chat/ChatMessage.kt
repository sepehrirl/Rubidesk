package ir.redlighte.rubidesk.data.chat

data class ChatMessage(
    val id: String,
    val text: String,
    val isOutgoing: Boolean,
    val time: String
)

fun appendOutgoingMessage(
    messages: List<ChatMessage>,
    draft: String,
    time: String
): List<ChatMessage> {
    val normalized = draft.trim()
    if (normalized.isEmpty()) return messages
    return messages + ChatMessage(
        id = "local-${messages.size + 1}",
        text = normalized,
        isOutgoing = true,
        time = time
    )
}
