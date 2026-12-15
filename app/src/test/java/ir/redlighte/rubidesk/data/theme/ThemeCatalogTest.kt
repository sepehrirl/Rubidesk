package ir.redlighte.rubidesk.data.theme

import org.junit.Assert.assertEquals
import org.junit.Assert.assertTrue
import org.junit.Test

class ThemeCatalogTest {
    @Test
    fun catalogContainsAUsefulVarietyOfThemes() {
        assertTrue(ThemeCatalog.presets.size >= 8)
    }

    @Test
    fun themeIdentifiersAreUnique() {
        val identifiers = ThemeCatalog.presets.map { it.id }
        assertEquals(identifiers.size, identifiers.toSet().size)
    }

    @Test
    fun defaultThemeExistsInCatalog() {
        assertTrue(ThemeCatalog.presets.any { it.id == ThemeCatalog.DEFAULT_ID })
    }

    @Test
    fun everyThemeHasAReadableNameAndValidColors() {
        ThemeCatalog.presets.forEach { preset ->
            assertTrue(preset.name.isNotBlank())
            assertTrue(preset.accent in 0xFF000000L..0xFFFFFFFFL)
            assertTrue(preset.background in 0xFF000000L..0xFFFFFFFFL)
            assertTrue(preset.surface in 0xFF000000L..0xFFFFFFFFL)
        }
    }
}
