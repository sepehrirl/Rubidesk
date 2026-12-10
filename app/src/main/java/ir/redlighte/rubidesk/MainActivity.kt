package ir.redlighte.rubidesk

import android.os.Bundle
import androidx.activity.ComponentActivity
import androidx.activity.compose.setContent
import androidx.compose.runtime.collectAsState
import androidx.compose.runtime.getValue
import androidx.compose.runtime.rememberCoroutineScope
import androidx.core.view.WindowCompat
import ir.redlighte.rubidesk.data.theme.ThemeCatalog
import ir.redlighte.rubidesk.data.theme.ThemePreferences
import ir.redlighte.rubidesk.ui.RubiDeskApp
import ir.redlighte.rubidesk.ui.theme.RubiDeskTheme
import kotlinx.coroutines.launch

class MainActivity : ComponentActivity() {
    private val themePreferences by lazy { ThemePreferences(applicationContext) }

    override fun onCreate(savedInstanceState: Bundle?) {
        super.onCreate(savedInstanceState)
        WindowCompat.setDecorFitsSystemWindows(window, false)

        setContent {
            val themeId by themePreferences.themeId.collectAsState(initial = ThemeCatalog.DEFAULT_ID)
            val scope = rememberCoroutineScope()

            RubiDeskTheme(themeId = themeId) {
                RubiDeskApp(
                    themeId = themeId,
                    onThemeSelected = { selectedId ->
                        scope.launch { themePreferences.setTheme(selectedId) }
                    }
                )
            }
        }
    }
}
