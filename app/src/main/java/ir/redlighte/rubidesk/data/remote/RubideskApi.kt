package ir.redlighte.rubidesk.data.remote

import kotlinx.coroutines.Dispatchers
import kotlinx.coroutines.withContext
import org.json.JSONObject
import java.net.HttpURLConnection
import java.net.URL

/** HTTPS client for the Cloudflare gateway. The APK never stores the bridge secret. */
class RubideskApi(
    private val baseUrl: String,
    private val connectionFactory: (URL) -> HttpURLConnection = {
        it.openConnection() as HttpURLConnection
    }
) {
    suspend fun register(username: String, password: String) =
        request("POST", "/v1/app/register", JSONObject().put("username", username).put("password", password))

    suspend fun login(username: String, password: String) =
        request("POST", "/v1/app/login", JSONObject().put("username", username).put("password", password))

    suspend fun appSession(token: String) =
        request("GET", "/v1/app/session", bearerToken = token)

    suspend fun logout(token: String) =
        request("POST", "/v1/app/logout", bearerToken = token)

    suspend fun startLogin(phone: String, appToken: String) = request("POST", "/v1/auth/start", JSONObject().put("phone", phone), bearerToken = appToken)
    suspend fun authStatus(appToken: String) = request("GET", "/v1/auth/status", bearerToken = appToken)
    suspend fun restoreSession(appToken: String) = request("POST", "/v1/auth/restore", bearerToken = appToken)
    suspend fun submitVerification(attemptId: String, challengeId: String, code: String, appToken: String) =
        request("POST", "/v1/auth/verify", JSONObject()
            .put("attempt_id", attemptId).put("challenge_id", challengeId).put("code", code), bearerToken = appToken)
    suspend fun chats(appToken: String) = request("GET", "/v1/chats", bearerToken = appToken)
    suspend fun messages(chatGuid: String, appToken: String): JSONObject {
        require(chatGuid.isNotBlank() && !chatGuid.contains('/')) { "Invalid chat identifier" }
        return request("GET", "/v1/chats/$chatGuid/messages", bearerToken = appToken)
    }
    suspend fun sendMessage(chatGuid: String, text: String, appToken: String) =
        request("POST", "/v1/messages", JSONObject().put("object_guid", chatGuid).put("text", text), bearerToken = appToken)

    private suspend fun request(method: String, path: String, body: JSONObject? = null, bearerToken: String? = null): JSONObject =
        withContext(Dispatchers.IO) {
            val base = baseUrl.trim().trimEnd('/')
            require(isSecureApiBaseUrl(base)) { "A valid HTTPS RubiDesk API address is required." }
            require(path.startsWith("/v1/")) { "Unsupported API route" }
            val connection = connectionFactory(URL(base + path))
            try {
                connection.requestMethod = method
                connection.connectTimeout = 12_000
                connection.readTimeout = 20_000
                connection.setRequestProperty("Accept", "application/json")
                if (!bearerToken.isNullOrBlank()) connection.setRequestProperty("Authorization", "Bearer $bearerToken")
                if (body != null) {
                    connection.doOutput = true
                    connection.setRequestProperty("Content-Type", "application/json; charset=utf-8")
                    connection.outputStream.use { it.write(body.toString().toByteArray(Charsets.UTF_8)) }
                }
                val status = connection.responseCode
                val stream = if (status in 200..299) connection.inputStream else connection.errorStream
                val raw = stream?.bufferedReader(Charsets.UTF_8)?.use { it.readText() }.orEmpty()
                val json = if (raw.isBlank()) JSONObject() else JSONObject(raw)
                if (status !in 200..299) throw RubideskApiException(status, json.optString("error", "request_failed"))
                json
            } finally {
                connection.disconnect()
            }
        }
}

class RubideskApiException(val statusCode: Int, val errorCode: String) : Exception(errorCode)

fun isSecureApiBaseUrl(value: String): Boolean {
    if (value.isBlank() || value.any(Char::isWhitespace)) return false
    val url = runCatching { URL(value) }.getOrNull() ?: return false
    return url.protocol == "https" && url.host.isNotBlank() &&
        url.userInfo == null && url.query == null && url.ref == null
}
