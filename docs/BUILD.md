# Build Guide

Detailed instructions for building QuickPay QR from source.

## 📋 Table of Contents

- [Prerequisites](#prerequisites)
- [Development Setup](#development-setup)
- [Building the Go Core](#building-the-go-core)
- [Building for Android](#building-for-android)
- [Building for Web](#building-for-web)
- [Building for iOS](#building-for-ios)
- [Troubleshooting](#troubleshooting)

---

## Prerequisites

### Required for All Platforms

| Tool | Version | Purpose |
|------|---------|---------|
| **Node.js** | 18.x or 20.x | JavaScript runtime |
| **npm/yarn/bun** | Latest | Package manager |
| **Go** | 1.26+ | Core business logic |
| **Git** | Any recent | Version control |

**Install Node.js:**
- Windows: Download from [nodejs.org](https://nodejs.org/)
- macOS: `brew install node`
- Linux: Use your package manager

**Install Go:**
- Download from [golang.org/dl](https://golang.org/dl/)
- Or use package managers: `brew install go`, `choco install golang`, etc.

### Android Development

| Tool | Version | Notes |
|------|---------|-------|
| **Android Studio** | Latest | Required for SDK/NDK |
| **Android SDK** | 34+ | Install via Android Studio |
| **Android NDK** | 27.1+ | Install via SDK Manager |
| **Java JDK** | 17+ | Bundled with Android Studio |

**Setup Android Studio:**
1. Download from [developer.android.com/studio](https://developer.android.com/studio)
2. Install and open Android Studio
3. Go to: Tools → SDK Manager
4. Install:
   - Android SDK Platform 34
   - Android SDK Build-Tools 34
   - NDK (Side by side) 27.1.x
5. Set environment variables:
   ```bash
   # Windows (System Environment Variables)
   ANDROID_HOME=C:\Users\YourName\AppData\Local\Android\Sdk
   ANDROID_NDK_HOME=C:\Users\YourName\AppData\Local\Android\Sdk\ndk\27.1.xxx
   
   # macOS/Linux (add to ~/.bashrc or ~/.zshrc)
   export ANDROID_HOME=$HOME/Library/Android/sdk
   export ANDROID_NDK_HOME=$ANDROID_HOME/ndk/27.1.xxx
   export PATH=$PATH:$ANDROID_HOME/platform-tools
   ```

### Additional Tools (Optional)

| Tool | Purpose |
|------|---------|
| **gomobile** | Build native mobile libraries (installed via script) |
| **keytool** | Generate Android signing keys (bundled with JDK) |
| **adb** | Android Debug Bridge (bundled with SDK) |

---

## Development Setup

### 1. Clone Repository

```bash
git clone https://github.com/YOUR_USERNAME/quick-pay.git
cd quick-pay
```

### 2. Install Dependencies

```bash
# Install Go dependencies
go mod download

# Install Node dependencies
cd app
npm install
# OR
yarn install
# OR
bun install
```

### 3. Verify Setup

```bash
# Check Go version
go version  # Should be 1.26+

# Check Node version
node --version  # Should be 18+

# Check gomobile (will be installed on first build)
go install golang.org/x/mobile/cmd/gomobile@latest
gomobile version
```

---

## Building the Go Core

The Go core is the heart of QuickPay QR, containing all business logic, encryption, and QR parsing.

### Web (WebAssembly)

**Windows:**
```powershell
cd C:\path\to\quick-pay
powershell -File scripts\build-wasm.ps1
```

**macOS/Linux:**
```bash
cd /path/to/quick-pay
bash scripts/build-wasm.sh
```

**What it does:**
- Compiles `cmd/wasm` to WebAssembly
- Outputs `app/public/quickpay.wasm` (~6 MB)
- Copies `wasm_exec.js` from Go runtime
- Takes ~30-60 seconds

**Output:**
```
app/public/
├── quickpay.wasm        # Go core compiled to WASM
└── wasm_exec.js         # Go WASM runtime
```

### Android/iOS (Native Library)

**Windows:**
```powershell
cd C:\path\to\quick-pay
powershell -File scripts\build-mobile-core.ps1
```

**macOS (for iOS):**
```bash
cd /path/to/quick-pay
bash scripts/build-mobile-core.sh ios
```

**Linux (for Android only):**
```bash
cd /path/to/quick-pay
bash scripts/build-mobile-core.sh android
```

**What it does:**
- Installs `gomobile` if not present
- Runs `gomobile init` (first time only, ~5 min)
- Binds `core/bridge` to native library
- Outputs:
  - Android: `app/modules/quickpay-core/android/libs/quickpaycore.aar` (~6 MB)
  - iOS: `app/modules/quickpay-core/ios/Quickpaycore.xcframework` (~12 MB, two archs)
- Takes ~2-5 minutes

**Manual build (if script fails):**
```bash
# Install gomobile
go install golang.org/x/mobile/cmd/gomobile@latest
go install golang.org/x/mobile/cmd/gobind@latest

# Initialize (first time)
gomobile init

# Build for Android
gomobile bind -target=android/arm64,android/amd64 \
  -androidapi 24 \
  -javapkg com.quickpay \
  -o app/modules/quickpay-core/android/libs/quickpaycore.aar \
  github.com/quickpay/quickpay/core/bridge

# Build for iOS (macOS only)
gomobile bind -target=ios \
  -o app/modules/quickpay-core/ios/Quickpaycore.xcframework \
  github.com/quickpay/quickpay/core/bridge
```

---

## Building for Android

### Development Build (with Metro)

**Start Metro bundler:**
```bash
cd app
npx expo start
```

**Run on device/emulator:**
```bash
# In another terminal
npx expo run:android

# Or press 'a' in the Metro terminal
```

**First run takes 5-10 minutes:**
- Gradle downloads dependencies
- Builds native modules
- Installs app on device

### Release APK

#### Step 1: Generate Signing Key

```bash
cd app/android/app

# Generate keystore
keytool -genkeypair -v -storetype PKCS12 \
  -keystore quickpay-release.keystore \
  -alias quickpay-release \
  -keyalg RSA -keysize 2048 \
  -validity 10000 \
  -storepass YOUR_STORE_PASSWORD \
  -keypass YOUR_KEY_PASSWORD \
  -dname "CN=YourName, OU=YourUnit, O=YourOrg, L=City, ST=State, C=US"

# Save passwords securely!
```

#### Step 2: Configure Signing

Edit `app/android/gradle.properties`:
```properties
QUICKPAY_UPLOAD_STORE_FILE=quickpay-release.keystore
QUICKPAY_UPLOAD_STORE_PASSWORD=YOUR_STORE_PASSWORD
QUICKPAY_UPLOAD_KEY_ALIAS=quickpay-release
QUICKPAY_UPLOAD_KEY_PASSWORD=YOUR_KEY_PASSWORD
```

**Security:**
- Keep `gradle.properties` out of git (add to `.gitignore`)
- For CI/CD, use environment variables instead
- Never commit passwords to the repository

#### Step 3: Build APK

```bash
cd app/android

# Clean previous builds
./gradlew clean

# Build release APK
./gradlew assembleRelease

# Output: app/android/app/build/outputs/apk/release/app-release.apk
```

**Build time:** 5-15 minutes (first time), 2-5 minutes (subsequent)

**APK size:** ~15-20 MB

#### Step 4: Verify APK

```bash
# Check signing
apksigner verify --print-certs app-release.apk

# Install on device
adb install app-release.apk

# Or share the APK file directly
```

### AAB (for Play Store)

```bash
cd app/android
./gradlew bundleRelease

# Output: app/android/app/build/outputs/bundle/release/app-release.aab
```

---

## Building for Web

### Development

```bash
cd app
npx expo start --web

# Opens http://localhost:8081 in browser
```

### Production Build

```bash
cd app

# Export static bundle
npx expo export --platform web --output-dir dist

# Output: app/dist/
# ├── _expo/
# │   └── static/js/      # Bundled JavaScript
# ├── assets/             # Images, fonts
# └── index.html          # Entry point
```

**Deploy to:**
- **Static hosting:** Netlify, Vercel, GitHub Pages, Cloudflare Pages
- **CDN:** CloudFront, Fastly
- **Self-hosted:** Nginx, Apache

**Example (Cloudflare Pages):**
```bash
# Install Wrangler CLI
npm install -g wrangler

# Deploy
cd app
npx expo export --platform web
wrangler pages deploy dist --project-name quickpay-qr
```

---

## Building for iOS

> **Note:** iOS builds require macOS with Xcode.

### Prerequisites (macOS only)

```bash
# Install Xcode from Mac App Store
# Install Xcode Command Line Tools
xcode-select --install

# Install CocoaPods
sudo gem install cocoapods
```

### Development Build

```bash
cd app
npx expo run:ios

# Or specify simulator
npx expo run:ios --simulator "iPhone 15 Pro"
```

### App Store Build

```bash
cd app/ios

# Install pods
pod install

# Open Xcode
open QuickPayQR.xcworkspace

# In Xcode:
# 1. Select "Any iOS Device" or your device
# 2. Product → Archive
# 3. Upload to App Store Connect
```

---

## Troubleshooting

### Common Issues

#### "JAVA_HOME is not set"

**Solution:**
```bash
# Windows
set JAVA_HOME=C:\Program Files\Android\Android Studio\jbr

# macOS/Linux
export JAVA_HOME=$(/usr/libexec/java_home)  # macOS
export JAVA_HOME=/path/to/android-studio/jbr  # Linux
```

#### "NDK not found"

**Solution:**
1. Open Android Studio
2. Tools → SDK Manager → SDK Tools tab
3. Check "NDK (Side by side)"
4. Click Apply
5. Set `ANDROID_NDK_HOME` to `$ANDROID_HOME/ndk/27.1.xxx`

#### "Metro bundler can't start"

**Solution:**
```bash
# Kill existing Metro processes
npx react-native start --reset-cache

# Or manually
killall node
rm -rf app/node_modules/.cache
npm start
```

#### "Build failed with hermesEnabled error"

**Solution:**
```bash
# Clean and rebuild
cd app/android
./gradlew clean
npx expo prebuild --clean
npx expo run:android
```

#### "QuickPayCore module not found"

**Solution:**
```bash
# Rebuild native module
cd /path/to/quick-pay
powershell -File scripts/build-mobile-core.ps1  # Windows
bash scripts/build-mobile-core.sh                # macOS/Linux

# Clean Gradle cache
cd app/android
./gradlew clean
./gradlew build --refresh-dependencies
```

#### "Java language server failed to allocate native memory"

If VS Code reports `Native memory allocation (malloc) failed` and the crash log
mentions `org.eclipse.jdt.ls`, the failure is in the Java language server, not
the app's Gradle build. This workspace limits the language server heap to 1 GB
in `.vscode/settings.json`. Reload the VS Code window to restart it. If the
error continues, close memory-intensive applications and check that Windows'
virtual memory is enabled and has sufficient free space.

#### "Out of memory during build"

**Solution:**

Edit `app/android/gradle.properties`:
```properties
org.gradle.jvmargs=-Xmx4096m -XX:MaxMetaspaceSize=512m
```

If using disk D: (Windows):
```properties
# Move Gradle cache to D:
org.gradle.user.home=D:\\gradle-cache
```

#### "WASM binary too large for browser"

**Solution:**
- Enable gzip/brotli compression on your server
- Use TinyGo instead of stdlib Go (reduces to ~1 MB, requires code changes)
- Serve WASM with `Content-Encoding: br` header

### Getting Help

- **GitHub Issues:** [github.com/YOUR_USERNAME/quick-pay/issues](https://github.com/YOUR_USERNAME/quick-pay/issues)
- **Expo Docs:** [docs.expo.dev](https://docs.expo.dev/)
- **Go Mobile:** [pkg.go.dev/golang.org/x/mobile/cmd/gomobile](https://pkg.go.dev/golang.org/x/mobile/cmd/gomobile)

---

## Build Performance Tips

### Speed Up Android Builds

```properties
# app/android/gradle.properties
org.gradle.daemon=true
org.gradle.parallel=true
org.gradle.configureondemand=true
org.gradle.caching=true
```

### Speed Up Metro Bundler

```json
// app/metro.config.js
module.exports = {
  resetCache: false,
  transformer: {
    minifierConfig: {
      keep_classnames: true,
      keep_fnames: true,
      mangle: {
        keep_classnames: true,
        keep_fnames: true,
      },
    },
  },
};
```

### Reduce WASM Size

Use build flags:
```bash
GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o quickpay.wasm cmd/wasm
```

---

**Next:** See [ARCHITECTURE.md](./ARCHITECTURE.md) for technical details about the codebase.
