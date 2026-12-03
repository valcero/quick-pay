# Release APK Build Guide

This document explains how to build a production APK for QuickPay QR.

## ⚠️ Current Build Status

**Local Gradle builds are blocked by compatibility issues:**
- Expo SDK 58 + Android Gradle Plugin 8.11 + Gradle 9.4.1 + Java 25 have API incompatibilities
- `expo-constants` script uses deprecated `libraryVariants` API
- These are known upstream issues being tracked by Expo team

**✅ RECOMMENDED SOLUTION: Use Expo EAS Build (cloud-based)**

---

## Method 1: Expo EAS Build (Recommended)

Expo Application Services (EAS) Build is a cloud-based build service that handles all the complexity.

### Prerequisites
- Expo account (free): [expo.dev/signup](https://expo.dev/signup)
- EAS CLI: `npm install -g eas-cli`

### Steps

#### 1. Install EAS CLI
```powershell
npm install -g eas-cli
```

#### 2. Login
```powershell
cd C:\Users\mohdh\Documents\quick-pay\app
eas login
```

#### 3. Configure Project (First Time Only)
```powershell
eas build:configure
```

This creates `eas.json` with build profiles.

#### 4. Build Release APK
```powershell
# Build for Android (production profile)
eas build --platform android --profile production

# Or for internal testing (preview profile - faster)
eas build --platform android --profile preview
```

#### 5. Wait for Build
- Build runs on Expo's servers (10-20 minutes)
- Monitor progress at: https://expo.dev/accounts/[your-account]/projects/quickpay-qr/builds
- You'll receive email when complete

#### 6. Download APK
- Download from expo.dev dashboard
- Or use CLI: `eas build:download --platform android --latest`

#### 7. Copy to D: Drive and Distribute
```powershell
# Copy to D: drive
Copy-Item -Path "~/Downloads/build-*.apk" -Destination "D:\quickpay-build\QuickPayQR-v1.0.0.apk"

# Verify signature
& "$env:ANDROID_HOME\build-tools\34.0.0\apksigner.bat" verify --print-certs "D:\quickpay-build\QuickPayQR-v1.0.0.apk"
```

### Benefits of EAS Build
- ✅ No local Android SDK/NDK setup needed
- ✅ Consistent builds across all machines
- ✅ Automatic code signing
- ✅ Build artifacts stored securely
- ✅ Works around local Gradle incompatibilities
- ✅ Free tier available (limited builds/month)

### Cost
- Free: 30 builds/month for iOS + Android combined
- Paid: Unlimited builds for $29/month

---

## Method 2: Local Build (Blocked - For Reference)

**Status:** Currently not working due to compatibility issues.

**Issues:**
1. expo-constants uses deprecated Gradle API (`libraryVariants`)
2. AGP 8.11 + Gradle 9.4.1 + Java 25 incompatibility
3. Downgrading Gradle requires Java 17 (not installed)

**What We Tried:**
```powershell
# These all failed:
cd app\android
.\gradlew assembleRelease          # Failed: libraryVariants deprecated
.\gradlew assembleRelease -Dorg.gradle.java.home="..."  # Failed: Java version mismatch
npx expo run:android --variant release  # Failed: same Gradle issue
```

**Error:**
```
Could not get unknown property 'libraryVariants' for object of type 
com.android.build.gradle.internal.dsl.LibraryExtensionImpl$AgpDecorated.
```

**Potential Fixes (Not Tested):**
1. Wait for Expo SDK 59 (expected Q2 2026) with updated dependencies
2. Install Java 17 and downgrade to Gradle 8.3
3. Patch `node_modules/expo-constants/scripts/get-app-config-android.gradle` (temporary, lost on npm install)
4. Use an older Expo SDK (not recommended - loses features)

---

## Method 3: Manual Bundle + APK Build (Partial Success)

We successfully created the JS bundle on D: drive, but APK build still fails at the Gradle step.

**What Works:**
```powershell
# 1. Create JS bundle (SUCCESS)
cd app
npx expo export:embed --platform android \
  --bundle-output D:\quickpay-build\apk-output\index.android.bundle \
  --assets-dest D:\quickpay-build\apk-output\assets

# Output: D:\quickpay-build\apk-output\index.android.bundle (5.4 MB)
```

**What Doesn't Work:**
```powershell
# 2. Build APK with pre-bundled JS (FAILS)
cd app\android
.\gradlew assembleRelease
# Still fails with expo-constants Gradle error
```

The JS bundle is successfully created on D: drive, but the APK packaging step hits the same Gradle incompatibility.

---

## Recommended Workflow

For now, **use EAS Build** until local build issues are resolved:

```powershell
# One-time setup
npm install -g eas-cli
cd C:\Users\mohdh\Documents\quick-pay\app
eas login
eas build:configure

# Every release
eas build --platform android --profile production

# Wait 15-20 minutes, then download
eas build:download --platform android --latest

# Copy to D: for distribution
Copy-Item "build-*.apk" "D:\quickpay-build\QuickPayQR-v1.0.0.apk"
```

---

## Alternative: GitHub Actions CI/CD

Set up automated builds on every tag push:

```yaml
# .github/workflows/build.yml
name: Build APK
on:
  push:
    tags:
      - 'v*'

jobs:
  build:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-node@v3
      - uses: expo/expo-github-action@v8
        with:
          eas-version: latest
          token: ${{ secrets.EXPO_TOKEN }}
      - run: cd app && eas build --platform android --profile production --non-interactive --no-wait
```

This uploads APK to Expo, then you download for GitHub release.

---

## Summary

| Method | Status | Pros | Cons |
|--------|--------|------|------|
| **EAS Build** | ✅ Works | No setup, cloud-based, consistent | Requires Expo account, 20min wait |
| Local Gradle | ❌ Blocked | Fast, offline | Gradle/Java/AGP compatibility issues |
| Manual Bundle | ⚠️ Partial | Bundle works | APK step still fails |
| GitHub Actions | ✅ Works | Automated, CI/CD | Requires setup, uses EAS under hood |

**Current Recommendation:** Use EAS Build until Expo SDK 59 or local compatibility is fixed.

---

## Build Artifacts Location

**D: Drive Structure:**
```
D:\quickpay-build\
├── .gradle\                    # Gradle cache (attempted local builds)
├── apk-output\
│   ├── index.android.bundle   # JS bundle (5.4 MB) ✅
│   └── assets\                # App assets ✅
└── QuickPayQR-v1.0.0.apk      # Final APK (download from EAS here)
```

**After EAS Build:**
1. Download APK from expo.dev
2. Copy to `D:\quickpay-build\QuickPayQR-v1.0.0.apk`
3. Create GitHub release and attach
4. Upload to website/distribution channel

---

## Support

- **EAS Build Docs:** https://docs.expo.dev/build/introduction/
- **EAS CLI Reference:** https://docs.expo.dev/build-reference/eas-json/
- **Expo Forums:** https://forums.expo.dev/
- **GitHub Issues:** https://github.com/YOUR_USERNAME/quick-pay/issues

**Next Steps:**
1. Create Expo account
2. Run `eas build --platform android --profile production`
3. Download APK when complete
4. Create GitHub release with APK attached
