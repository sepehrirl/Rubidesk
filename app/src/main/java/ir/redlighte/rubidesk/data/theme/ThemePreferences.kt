package ir.redlighte.rubidesk.data.theme

import android.content.Context
import androidx.datastore.preferences.core.edit
import androidx.datastore.preferences.core.stringPreferencesKey
import androidx.datastore.preferences.preferencesDataStore
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.map

private val Context.rubiDeskDataStore by preferencesDataStore(name = "rubidesk_preferences")

class ThemePreferences(private val context: Context) {
    private val themeKey = stringPreferencesKey("selected_theme")

    val themeId: Flow<String> = context.rubiDeskDataStore.data.map { preferences ->
        preferences[themeKey] ?: ThemeCatalog.DEFAULT_ID
    }

    suspend fun setTheme(id: String) {
        val safeId = ThemeCatalog.presets.firstOrNull { it.id == id }?.id
            ?: ThemeCatalog.DEFAULT_ID
        context.rubiDeskDataStore.edit { preferences ->
            preferences[themeKey] = safeId
        }
    }
}
