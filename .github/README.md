# QuickPay QR

<div align="center">

![QuickPay QR Icon](../app/assets/icon.png)

**Save your "receive money" QR once. The app opens straight to it.**

[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](../LICENSE)
[![Platform](https://img.shields.io/badge/Platform-Android%20%7C%20Web-green.svg)](#platform-support)
[![Go](https://img.shields.io/badge/Go-1.26-00ADD8.svg)](https://golang.org/)
[![React Native](https://img.shields.io/badge/React%20Native-0.88-61DAFB.svg)](https://reactnative.dev/)

[Features](#features) • [Download](#download) • [Build](#build-from-source) • [Architecture](#architecture) • [Contributing](#contributing)

</div>

---

## 🎯 Why QuickPay QR?

When someone needs to pay you, they need your QR **right now**. Not after navigating menus, not after unlocking, not after waiting for an app to load. **Just your QR, full screen, bright, and ready.**

QuickPay QR does one thing: shows your payment QR instantly, with screen-on and brightness at 100%, so the payer can scan and go.

## ✨ Features

- **📸 Scan or Upload** - Add QR codes by scanning with camera or uploading screenshots from gallery
- **⚡ Instant Display** - Opens directly to your main QR, full screen
- **🔆 Bright & Awake** - Screen brightness 100%, stay-awake enabled while displaying
- **🔐 Encrypted** - AES-256-GCM encryption at rest, keys in hardware-backed storage (Android)
- **🔒 Biometric Lock** - Optional Face ID / fingerprint protection
- **📱 Multiple Profiles** - Save personal, shop, or multiple business QRs
- **🌓 Dark Mode** - Automatic light/dark theme support
- **🌐 Cross-Platform** - Works on Android, Web, and iOS (native module pending)
- **🚫 No Account** - Zero sign-up, no analytics, fully local-first
- **🗑️ Full Control** - "Delete all my data" erases everything instantly

## 📥 Download

### Android (Recommended)

**APK Direct Download:** [Latest Release](https://github.com/YOUR_USERNAME/quick-pay/releases/latest)

> **Note:** Building the APK requires Android development tools. See [Build from Source](#build-from-source) for instructions, or run via Expo Dev Client.

**System Requirements:**
- Android 7.0+ (API 24+)
- 64-bit device (ARM64 or x86_64)
- ~15 MB storage

**Installation:**
1. Download the `.apk` file on your Android device
2. Allow "Install unknown apps" for your browser when prompted
3. Open the downloaded file and install
4. Google Play Protect may warn about "unknown developer" - this is expected for apps outside the Play Store

### Web

**Live Demo:** [https://quick-pay-v1.mohdhamzarehman.workers.dev](https://quick-pay-v1.mohdhamzarehman.workers.dev)

Data stays in your browser. Works on desktop and mobile browsers.

> **Security Note:** Web storage is less secure than native (keys stored alongside ciphertext). For sensitive payment QRs, use the Android app.

### iOS

iOS support is pending. The Go core builds for iOS via gomobile, but the native module hasn't been integrated yet. Contributions welcome!

## 🏗️ Architecture

QuickPay QR uses a unique hybrid architecture:

```
┌─────────────────────────────────────────┐
│   React Native + React Native Web (UI)  │
│            (Expo Framework)              │
├─────────────────────────────────────────┤
│           TypeScript Bridge             │
├──────────────┬───────────────┬──────────┤
│   Go WASM    │  Go Native    │  Fallback│
│  (Browser)   │  (gomobile)   │   (TS)   │
├──────────────┴───────────────┴──────────┤
│          Go Core (Business Logic)       │
│  • UPI/EMV Parser   • QR Image Decoder  │
│  • Encryption       • Profile Manager   │
└─────────────────────────────────────────┘
```

**Why Go + React Native?**
- **Go** handles security-critical operations (parsing, validation, encryption) in a type-safe, tested core
- **Same Go code** runs on web (WASM) and Android/iOS (gomobile) - no logic duplication
- **React Native** provides native UX and hardware access (camera, biometrics, screen control)
- **react-native-web** enables the same UI on desktop browsers

See [`docs/ARCHITECTURE.md`](../docs/ARCHITECTURE.md) for deep technical details.

## 🚀 Build from Source

### Prerequisites

**All Platforms:**
- Node.js 18+ and npm/yarn/bun
- Go 1.26+

**Android:**
- Android Studio with SDK 34+
- NDK 27.1+
- Java 17+ (bundled with Android Studio)

**Web:**
- Nothing extra needed

### Quick Start (Development)

```bash
# 1. Clone and install dependencies
git clone https://github.com/YOUR_USERNAME/quick-pay.git
cd quick-pay/app
npm install

# 2. Build the Go core for web
cd ..
powershell -File scripts/build-wasm.ps1  # Windows
# OR
bash scripts/build-wasm.sh               # macOS/Linux

# 3. Start Expo dev server
cd app
npx expo start

# Choose platform:
# - Press 'w' for web
# - Press 'a' for Android (needs device/emulator)
```

### Production Build (Android APK)

```bash
# 1. Build native Go core
cd quick-pay
powershell -File scripts/build-mobile-core.ps1  # Windows
# OR
bash scripts/build-mobile-core.sh               # macOS/Linux

# 2. Create release keystore (first time only)
cd app/android/app
keytool -genkey -v -keystore quickpay-release.keystore \
  -alias quickpay-release -keyalg RSA -keysize 2048 \
  -validity 10000

# 3. Set signing config in app/android/gradle.properties
QUICKPAY_UPLOAD_STORE_FILE=quickpay-release.keystore
QUICKPAY_UPLOAD_STORE_PASSWORD=your_password
QUICKPAY_UPLOAD_KEY_ALIAS=quickpay-release
QUICKPAY_UPLOAD_KEY_PASSWORD=your_password

# 4. Build APK
cd app/android
./gradlew assembleRelease

# APK location: app/android/app/build/outputs/apk/release/app-release.apk
```

**Troubleshooting builds:** See [`docs/BUILD.md`](../docs/BUILD.md)

## 🧪 Testing

```bash
# Go tests
go test ./core/...

# TypeScript tests
cd app
npx tsc --noEmit

# Run all checks
npm run test
```

## 📱 Platform Support

| Platform | Status | Encryption | Native Features |
|----------|--------|------------|-----------------|
| Android (64-bit) | ✅ Fully Supported | ✅ AES-256-GCM | ✅ Camera, Biometrics, Screen Control |
| Web (Desktop/Mobile) | ✅ Fully Supported | ✅ AES-256-GCM | ⚠️ Camera only, keys less secure |
| iOS | 🚧 Core Ready | ✅ AES-256-GCM | 🚧 Needs native module integration |
| Expo Go (Dev) | ✅ Dev Only | ❌ No encryption | ⚠️ Uses TS fallback |

## 🤝 Contributing

Contributions are welcome! Areas needing help:

- **iOS Native Module** - Integrate the Go core with iOS via gomobile
- **UI Tests** - Add Jest + React Native Testing Library tests
- **Translations** - Add i18n support for multiple languages
- **Icons & Branding** - Current icons are placeholders

See [`CONTRIBUTING.md`](./CONTRIBUTING.md) for guidelines.

## 🔐 Security

- **Local-First:** Payment QRs never leave your device (unless you enable optional sync)
- **Encrypted at Rest:** AES-256-GCM with keys in hardware-backed storage on Android
- **Input Validation:** All QR payloads validated in Go before storage
- **No Analytics:** Zero tracking, zero telemetry
- **Open Source:** Audit the code yourself

**Found a security issue?** Email security@quickpay.example.com (do not open public issues for vulnerabilities).

## 📜 License

MIT License - see [`LICENSE`](../LICENSE) file for details.

## 🙏 Acknowledgments

- **Expo** - Cross-platform framework
- **React Native** - Native UI components
- **Go** - Core business logic and crypto
- **gozxing** - QR code detection from images
- **Community** - For feature requests and bug reports

---

<div align="center">

**Made with ❤️ for instant payments**

[Report Bug](https://github.com/YOUR_USERNAME/quick-pay/issues) • [Request Feature](https://github.com/YOUR_USERNAME/quick-pay/issues) • [Discussions](https://github.com/YOUR_USERNAME/quick-pay/discussions)

</div>
