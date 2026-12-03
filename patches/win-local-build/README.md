# Windows local-build patches (SDK 58 / AGP 8.11)

Expo SDK 58's shipped Gradle scripts use two AGP APIs that were removed in
AGP 8.11, which breaks every local Gradle build (debug and release). These
patched copies fix that. If you reinstall node_modules, re-apply them:

```powershell
Copy-Item .\patches\win-local-build\get-app-config-android.gradle `
  .\app\node_modules\expo\node_modules\expo-constants\scripts\get-app-config-android.gradle -Force
Copy-Item .\patches\win-local-build\expo-modules-core-android-build.gradle `
  .\app\node_modules\expo-modules-core\android\build.gradle -Force
```

## What was changed

1. `get-app-config-android.gradle` (expo-constants 58.0.16): replaced the
   removed `project.android.libraryVariants` iteration with a fixed
   `["debug", "release"]` list, hooking `pre<Variant>Build` tasks via
   `tasks.matching {}`.

2. `expo-modules-core/android/build.gradle`: `android.ndkDirectory` was
   removed in AGP 8.11. Its only use (locating llvm-strip for the optional
   prebuilt-natives cache) now falls back to `null` via try/catch.

## Related module change

`app/modules/quickpay-core/android/build.gradle` no longer depends on
`libs/quickpaycore.aar` directly (AGP 8.11 rejects local .aar dependencies
inside library modules). `scripts/build-mobile-core.ps1` now extracts
`classes.jar` + `jni/` from the aar into `libs/quickpaycore/`, and the module
consumes those instead.

## Build command

```powershell
cd app\android
$env:GRADLE_USER_HOME = "D:\quickpay-build\.gradle"
$env:JAVA_HOME = "C:\Program Files\Android\Android Studio\jbr"
.\gradlew assembleDebug   # or assembleRelease (signing config already set)
```

APK output: `app\build\outputs\apk\debug\app-debug.apk`
(or `...\release\app-release.apk`)
