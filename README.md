# RubiDesk

**A New Dimension of Rubika.**

RubiDesk is an Android-first alternative client concept for Rubika, focused on a custom Liquid Glass interface and extensive theme customization.

> Current status: Android UI, app identity, and an isolated per-user Rubika bridge API are implemented on the development branch. This is **not a production-connected release**: the bridge is not deployed, durable session recovery and origin restrictions are still pending, and end-to-end account connectivity has not been verified. Review Rubika's current terms and the third-party library's license before using a real account.

## Current stack

- Kotlin
- Jetpack Compose + Material 3
- Android DataStore for local theme preferences
- Cloudflare Worker source is the intended public HTTPS gateway. It injects a private bridge credential and forwards the user's app session separately; it must not be bypassable through direct bridge-origin access.

## Repository layout

- `app/`: Android application
- `gradle/`: version catalog
- `cloudflare/worker/`: Cloudflare HTTPS gateway, Durable Object rate limiter, and configuration
- `deploy/`: private Docker Compose topology for the Go bridge, PostgreSQL, and Cloudflare Tunnel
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

The Android UI still includes demo conversation content. The development branch contains authenticated account API plumbing, but no deployed Rubika connection is available yet.
