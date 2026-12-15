package ir.redlighte.rubidesk.ui.theme

import androidx.compose.material3.MaterialTheme
import androidx.compose.material3.darkColorScheme
import androidx.compose.material3.lightColorScheme
import androidx.compose.runtime.Composable
import androidx.compose.ui.graphics.Color
import ir.redlighte.rubidesk.data.theme.ThemeCatalog
import ir.redlighte.rubidesk.data.theme.ThemePreset

@Composable
fun RubiDeskTheme(
    themeId: String,
    content: @Composable () -> Unit
) {
    val preset = ThemeCatalog.find(themeId)
    val accent = Color(preset.accent)
    val background = Color(preset.background)
    val surface = Color(preset.surface)

    val colors = if (preset.isDark) {
        darkColorScheme(
            primary = accent,
            onPrimary = Color(0xFF07130E),
            secondary = accent.copy(alpha = 0.78f),
            background = background,
            onBackground = Color(0xFFF4F7F5),
            surface = surface,
            onSurface = Color(0xFFF4F7F5),
            surfaceVariant = surface.copy(alpha = 0.82f),
            onSurfaceVariant = Color(0xFFB7C7BF),
            outline = accent.copy(alpha = 0.28f)
        )
    } else {
        lightColorScheme(
            primary = accent,
            onPrimary = Color.White,
            secondary = accent.copy(alpha = 0.82f),
            background = background,
            onBackground = Color(0xFF17211D),
            surface = surface,
            onSurface = Color(0xFF17211D),
            surfaceVariant = surface.copy(alpha = 0.88f),
            onSurfaceVariant = Color(0xFF58655F),
            outline = accent.copy(alpha = 0.30f)
        )
    }

    MaterialTheme(
        colorScheme = colors,
        content = content
    )
}
