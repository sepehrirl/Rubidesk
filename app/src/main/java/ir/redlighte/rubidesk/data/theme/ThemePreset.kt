package ir.redlighte.rubidesk.data.theme

data class ThemePreset(
    val id: String,
    val name: String,
    val subtitle: String,
    val accent: Long,
    val background: Long,
    val surface: Long,
    val isDark: Boolean
)

object ThemeCatalog {
    const val DEFAULT_ID = "emerald"

    val presets = listOf(
        ThemePreset("emerald", "Emerald Glass", "سبز زمردی", 0xFF45D6A0L, 0xFF071711L, 0xFF10271FL, true),
        ThemePreset("midnight", "Midnight Purple", "بنفش نیمه‌شب", 0xFFB69CFFL, 0xFF100D1CL, 0xFF211A32L, true),
        ThemePreset("ocean", "Ocean Blue", "آبی اقیانوسی", 0xFF63B8FFL, 0xFF071522L, 0xFF10283BL, true),
        ThemePreset("crimson", "Crimson Night", "قرمز یاقوتی", 0xFFFF7185L, 0xFF1B0A10L, 0xFF32131DL, true),
        ThemePreset("amber", "Amber Glow", "کهربایی", 0xFFFFC46BL, 0xFF1B1308L, 0xFF30210FL, true),
        ThemePreset("rose", "Rose Quartz", "رز کوارتز", 0xFFFF8FC7L, 0xFF1C1019L, 0xFF33202DL, true),
        ThemePreset("arctic", "Arctic Frost", "یخی روشن", 0xFF167F86L, 0xFFF0FAFBL, 0xFFFFFFFFL, false),
        ThemePreset("silver", "Silver Frost", "نقره‌ای", 0xFF566779L, 0xFFF1F4F7L, 0xFFFFFFFFL, false),
        ThemePreset("lavender", "Lavender Mist", "اسطوخودوسی", 0xFF7355B8L, 0xFFF6F1FFL, 0xFFFFFFFFL, false),
        ThemePreset("solar", "Solar Flare", "آفتابی", 0xFF9A5A13L, 0xFFFFF7ECL, 0xFFFFFFFFL, false),
        ThemePreset("graphite", "Graphite", "ذغالی", 0xFFB8C2CCL, 0xFF11161CL, 0xFF202832L, true),
        ThemePreset("mint", "Mint Breeze", "نعنایی", 0xFF238B68L, 0xFFEFFAF4L, 0xFFFFFFFFL, false)
    )

    fun find(id: String): ThemePreset =
        presets.firstOrNull { it.id == id } ?: presets.first { it.id == DEFAULT_ID }
}
