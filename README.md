# RubiDesk

**A visual skin concept for Rubika.**

RubiDesk is an Android visual prototype focused on a refreshed Rubika-inspired interface, Liquid Glass styling, navigation, and theme customization.

## Scope

RubiDesk is only a visual skin/prototype:
- It contains no independent account system.
- It does not sign in to Rubika or access real chats, contacts, or messages.
- It has no backend, database, Cloudflare service, or deployment server.
- Sample conversations and contacts are fictional preview data.
- Theme preferences are stored locally on the device.

This standalone app does not modify the official Rubika app. Applying a theme inside the official app would require an extension or theme mechanism explicitly supported by Rubika.

## Android app

- Kotlin
- Jetpack Compose + Material 3
- Android DataStore for local theme preferences
- Liquid Glass-inspired components
- 12 built-in themes
- Chat list, conversation preview, contacts preview, and Theme Studio

## Build

The project uses Android Gradle Plugin 8.13.2, Kotlin 2.2.21, Java 17 and compileSdk 36.

A Gradle 8.13 installation and Android SDK 36 are required.

```bash
gradle assembleDebug
gradle testDebugUnitTest
```

The repository does not include the Gradle wrapper JAR. CI installs the pinned Gradle distribution directly. Generate a wrapper locally with:

```bash
gradle wrapper --gradle-version 8.13
```

Then use `./gradlew` (or `gradlew.bat` on Windows).

## Project structure

- `app/`: Android UI and local theme preferences
- `gradle/`: Gradle version catalog
- `PRODUCT.md`: product scope
- `ARCHITECTURE.md`: app architecture
- `ACCEPTANCE.md`: visual prototype acceptance criteria
- `AGENTS.md`: development rules
