package ir.redlighte.rubidesk.data.remote

import org.junit.Assert.assertFalse
import org.junit.Assert.assertTrue
import org.junit.Test

class ApiBaseUrlTest {
    @Test fun acceptsHttpsGateway() {
        assertTrue(isSecureApiBaseUrl("https://rubidesk.example.workers.dev"))
    }
    @Test fun rejectsPlainHttpAndMalformedAddresses() {
        assertFalse(isSecureApiBaseUrl("http://rubidesk.example"))
        assertFalse(isSecureApiBaseUrl(""))
        assertFalse(isSecureApiBaseUrl("not-a-url"))
    }
    @Test fun rejectsCredentialsAndUrlFragments() {
        assertFalse(isSecureApiBaseUrl("https://user:pass@example.com"))
        assertFalse(isSecureApiBaseUrl("https://example.com/#token"))
    }
}
