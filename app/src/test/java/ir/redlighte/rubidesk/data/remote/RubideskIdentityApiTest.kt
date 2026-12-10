package ir.redlighte.rubidesk.data.remote

import kotlinx.coroutines.runBlocking
import org.junit.Assert.assertEquals
import org.junit.Assert.assertNull
import org.junit.Assert.assertTrue
import org.junit.Test
import java.io.ByteArrayInputStream
import java.io.ByteArrayOutputStream
import java.io.InputStream
import java.io.OutputStream
import java.net.HttpURLConnection
import java.net.URL

class RubideskIdentityApiTest {
    @Test
    fun appSessionSendsUserBearerTokenOnlyToSessionRoute() = runBlocking {
        lateinit var connection: RecordingConnection
        val api = RubideskApi("https://gateway.example") {
            RecordingConnection(it).also { created -> connection = created }
        }

        api.appSession("rdb_test_token")

        assertEquals("/v1/app/session", connection.url.path)
        assertEquals("Bearer rdb_test_token", connection.getRequestProperty("Authorization"))
    }

    @Test
    fun rubikaAccountRequestsRequireAndSendAppUserBearerToken() = runBlocking {
        lateinit var connection: RecordingConnection
        val api = RubideskApi("https://gateway.example") {
            RecordingConnection(it).also { created -> connection = created }
        }

        api.authStatus("rdb_user_session_token")

        assertEquals("/v1/auth/status", connection.url.path)
        assertEquals("Bearer rdb_user_session_token", connection.getRequestProperty("Authorization"))
    }

    @Test
    fun restoreSessionUsesAuthenticatedRestoreRoute() = runBlocking {
        lateinit var connection: RecordingConnection
        val api = RubideskApi("https://gateway.example") {
            RecordingConnection(it).also { created -> connection = created }
        }

        api.restoreSession("rdb_user_session_token")

        assertEquals("/v1/auth/restore", connection.url.path)
        assertEquals("Bearer rdb_user_session_token", connection.getRequestProperty("Authorization"))
    }

    @Test
    fun loginDoesNotSendAnExistingUserBearerToken() = runBlocking {
        lateinit var connection: RecordingConnection
        val api = RubideskApi("https://gateway.example") {
            RecordingConnection(it).also { created -> connection = created }
        }

        api.login("sepehr", "a-long-test-password")

        assertEquals("/v1/app/login", connection.url.path)
        assertNull(connection.getRequestProperty("Authorization"))
        assertTrue(connection.body.toString().contains("\"username\":\"sepehr\""))
    }

    private class RecordingConnection(url: URL) : HttpURLConnection(url) {
        val body = ByteArrayOutputStream()
        override fun connect() = Unit
        override fun disconnect() = Unit
        override fun usingProxy() = false
        override fun getResponseCode(): Int = HTTP_OK
        override fun getInputStream(): InputStream =
            ByteArrayInputStream("{\"status\":\"authenticated\"}".toByteArray())
        override fun getOutputStream(): OutputStream = body
    }
}
