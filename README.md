# QuickPay QR

Save your "receive money" QR once. The app opens straight to it, full screen, with the screen kept on and brightness at 100%, so the person paying you can scan it right away.

Your payment details stay on your device. They are encrypted at rest with AES-256-GCM and never uploaded unless you turn on the optional sync, which only ever sends ciphertext.

---

> **📱 For detailed setup, features, and downloads:** See the [**GitHub README**](./.github/README.md)
>
> **🏗️ For build instructions:** See [**BUILD.md**](./docs/BUILD.md)
>
> **🤝 To contribute:** See [**CONTRIBUTING.md**](./.github/CONTRIBUTING.md)

---

## Quick Links

- 📥 [**Download**](./.github/README.md#download) - Get the Android APK or use the web version
- 📸 [**Screenshots**](./screenshots/) - See the Upload from Gallery feature
- 🏗️ [**Architecture**](./docs/ARCHITECTURE.md) - Technical deep dive
- 🔄 [**Changelog**](./CHANGELOG.md) - What's new
- 📝 [**License**](./LICENSE) - MIT License

## Features at a Glance

✨ **Instant Display** - Opens directly to your QR, full screen  
📸 **Scan or Upload** - Add QR codes by camera or from gallery  
🔐 **Encrypted** - AES-256-GCM at rest, hardware-backed keys  
🔒 **Biometric Lock** - Optional Face ID/fingerprint  
📱 **Multiple Profiles** - Personal, shop, business QRs  
🌐 **Cross-Platform** - Android, Web, iOS (pending)  
🚫 **No Account** - Zero sign-up, fully local-first

## Download

**Android:** [Latest Release](https://github.com/YOUR_USERNAME/quick-pay/releases/latest) (APK)  
**Web:** [https://quick-pay-v1.mohdhamzarehman.workers.dev](https://quick-pay-v1.mohdhamzarehman.workers.dev)  
**iOS:** Coming soon (native module pending)

## How it's built

```
core/        Go domain logic: upi (parse/validate), qrimg (decode QR from image), presets (profiles), vault (AES-256-GCM), bridge (string API)
cmd/wasm/    Go core -> WebAssembly for the browser
cmd/api/     Optional Go + PostgreSQL service that stores client-encrypted sync blobs only
internal/    syncstore (Postgres + in-memory)
migrations/  SQL for the optional service
app/         Expo (React Native + react-native-web) UI for web, Android and iOS
  modules/quickpay-core/   Local Expo module that exposes the Go core to Android
  plugins/                 Config plugins (release signing, ABIs)
scripts/     build-wasm and build-mobile-core (gomobile), each as .sh and .ps1
docs/        ARCHITECTURE.md, BUILD.md: trade-offs, security, storage, build instructions
```

The same Go code runs everywhere: as WebAssembly in the browser and as a native library on Android. All of it is called through one string-in, string-out API in `core/bridge`.

## Development Setup

```bash
# 1. Clone
git clone https://github.com/YOUR_USERNAME/quick-pay.git
cd quick-pay

# 2. Install dependencies
cd app && npm install

# 3. Build Go core for web
cd .. && powershell -File scripts/build-wasm.ps1  # Windows
# OR
bash scripts/build-wasm.sh  # macOS/Linux

# 4. Start dev server
cd app && npx expo start
# Press 'w' for web, 'a' for Android
```

For production builds and Android/iOS setup, see [**BUILD.md**](./docs/BUILD.md).

## Platform status

| Platform | Core | Encrypted at rest | Notes |
|---|---|---|---|
| Android (dev or release build) | Go, native (gomobile) | Yes | 64-bit devices only (`arm64-v8a`, `x86_64`) |
| Web | Go, WebAssembly | Yes | Key sits in the same browser storage as the data. See `docs/ARCHITECTURE.md`. |
| iOS | TypeScript fallback | **No** | Native module not built for iOS yet |
| Expo Go (any phone) | TypeScript fallback | **No** | For UI work only. Settings shows "encryption is off". |

Builds that use the TypeScript fallback must not be shipped.

## Contributing

Contributions welcome! See [**CONTRIBUTING.md**](./.github/CONTRIBUTING.md) for guidelines.

Areas needing help:
- iOS native module integration
- UI tests (Jest + React Native Testing Library)
- Translations (i18n)
- Icons and branding

## License

MIT License - see [LICENSE](./LICENSE) file for details.

## Requirements

- Go 1.26.4 or later
- Node.js 22.13+ or 24.3+
- For Android: Android Studio, with the SDK, an NDK and CMake. Android Studio's bundled JDK (`jbr`) is enough.

## Run it

### Tests

```powershell
go test ./...
cd app; npx tsc --noEmit
```

### Web

```powershell
./scripts/build-wasm.ps1          # macOS/Linux: sh scripts/build-wasm.sh
cd app
npm install
npx expo start --web              # http://localhost:8081
```

The browser only allows the camera on `localhost` or over HTTPS. On other devices on your network, use **Paste** instead of **Scan**.

### Android

Build the Go core into an Android library first. Run this again whenever anything under `core/` changes.

```powershell
./scripts/build-mobile-core.ps1   # macOS/Linux: sh scripts/build-mobile-core.sh
```

Then build and install a development build on a connected device or emulator:

```powershell
cd app
npm run android                   # expo run:android
```

On Windows, long project paths can break the native C++ build. Enable long paths in Windows. If the SDK's CMake ships an old `ninja.exe` (1.10), replace it with ninja 1.12 or later.

### UI only, with Expo Go

```powershell
cd app
npx expo start                    # scan the QR with Expo Go
```

Expo Go cannot load the Go module, so the app uses the unencrypted TypeScript fallback.

### Optional sync backend

```powershell
go run ./cmd/api                  # in-memory store, listens on :8080
# With Postgres:
psql "$env:DATABASE_URL" -f migrations/001_sync_blobs.sql
$env:DATABASE_URL="postgres://user:pass@localhost:5432/quickpay"; go run ./cmd/api
```

Settings: `DATABASE_URL` (optional, in-memory without it), `ADDR` (default `:8080`) and `ALLOWED_ORIGIN` (CORS, default `*`, so set it in production). Routes: `GET /healthz` and `GET`, `PUT`, `DELETE /v1/sync/{id}`. The app doesn't call the sync service yet.

## Release APK (Android)

Release builds are signed with your own key. `app/plugins/withReleaseSigning.js` reads the key from Gradle properties, which you keep **outside the repo** in `~/.gradle/gradle.properties`, or in `$GRADLE_USER_HOME/gradle.properties` if you set that:

```properties
QUICKPAY_UPLOAD_STORE_FILE=C:/path/to/quickpay-release.jks
QUICKPAY_UPLOAD_KEY_ALIAS=quickpay
QUICKPAY_UPLOAD_STORE_PASSWORD=...
QUICKPAY_UPLOAD_KEY_PASSWORD=...
```

Create a key once with `keytool -genkeypair -keystore quickpay-release.jks -alias quickpay -keyalg RSA -keysize 4096 -validity 10000`. **Back up the key and its password.** Android installs an update only if it's signed with the same key.

```powershell
./scripts/build-mobile-core.ps1
cd app
npx expo prebuild --platform android
cd android
./gradlew :app:assembleRelease    # build only :app; plain assembleRelease fails on the local .aar
# Output: app/android/app/build/outputs/apk/release/app-release.apk
```

If the properties are missing, the release build falls back to the debug key. That build is fine for testing but not for distribution.

## Before publishing

- Replace `com.example.quickpayqr` in `app/app.json` with your own app ID. Changing it later creates a new app.
- Check that Settings does **not** show "encryption is off".
- iOS: build the Go core for iOS and add the Swift side of `app/modules/quickpay-core`.
- Web: serve with a strict Content Security Policy, as described in `docs/ARCHITECTURE.md`.

## Docs

`docs/ARCHITECTURE.md` covers the design decisions, the security model and its limits, on-device storage, the sync design, the UI spec and known limitations.

## License

[MIT](LICENSE) © 2026 Mohammad Hamza
