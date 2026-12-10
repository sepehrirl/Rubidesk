# RubiDesk

**A New Dimension of Rubika.**

RubiDesk is an Android-first alternative client concept for Rubika, focused on a custom Liquid Glass interface and extensive theme customization.

> Current status: Android UI foundation and Theme Studio are being built with demo data. Real Rubika account connectivity is **not implemented** and will only be added after a supported, permitted API contract is verified.

## Current stack

- Kotlin
- Jetpack Compose + Material 3
- Android DataStore for local theme preferences
- Cloudflare Worker source is reserved for clearly defined supporting services; no account credentials or message contents are sent to it.

## Repository layout

- `app/`: Android application
- `gradle/`: version catalog
- `cloudflare/worker/`: minimal companion Worker health endpoint
- `PRODUCT.md`: product scope
- `ARCHITECTURE.md`: architecture and security boundaries
- `ACCEPTANCE.md`: acceptance criteria
- `AGENTS.md`: engineering rules

## Build

The project uses Android Gradle Plugin 8.13.2, Kotlin 2.2.21, Java 17 and compileSdk 36.

A Gradle 8.13 installation and Android SDK 36 are required.

```bash
gradle assembleDebug
gradle testDebugUnitTest
```

The repository currently does not include the Gradle wrapper JAR. CI installs the pinned Gradle distribution directly. Generate a wrapper locally with:

```bash
gradle wrapper --gradle-version 8.13
```

Then use `./gradlew` (or `gradlew.bat` on Windows).

## Current demo behavior

- Chat list with clearly fictional sample conversations
- Search and local filters
- Contacts placeholder
- Theme Studio with 12 built-in themes
- Selected theme persisted locally

No real Rubika account is connected in this build.
