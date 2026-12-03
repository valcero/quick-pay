# Release Instructions

This document describes how to create and publish a new release of QuickPay QR.

## Pre-Release Checklist

- [ ] All tests pass: `go test ./core/...`
- [ ] TypeScript typechecks: `cd app && npx tsc --noEmit`
- [ ] Code reviewed and merged to `main`
- [ ] `CHANGELOG.md` updated with new features and fixes
- [ ] Version bumped in:
  - `app/app.json` (`version` field)
  - `app/package.json` (`version` field)
- [ ] Screenshots updated (if UI changed)
- [ ] Documentation updated (README, BUILD.md, etc.)

## Building Release APK

### Method 1: Via Expo EAS (Recommended)

**Prerequisites:**
- Expo account ([expo.dev](https://expo.dev/signup))
- EAS CLI: `npm install -g eas-cli`

**Steps:**
```bash
# 1. Login to Expo
eas login

# 2. Configure project (first time only)
cd app
eas build:configure

# 3. Build release APK
eas build --platform android --profile production

# Wait 10-20 minutes
# Download APK from expo.dev when build completes
```

**Benefits:**
- Cloud-based, no local Android setup needed
- Consistent builds across machines
- Automatic code signing
- Build artifacts stored on Expo servers

### Method 2: Local Build

**Prerequisites:**
- Android Studio with SDK/NDK installed
- Keystore configured (see [BUILD.md](./BUILD.md#step-1-generate-signing-key))

**Steps:**
```bash
# 1. Build native Go core
cd /path/to/quick-pay
powershell -File scripts/build-mobile-core.ps1  # Windows
bash scripts/build-mobile-core.sh                # macOS/Linux

# 2. Build APK
cd app/android
./gradlew clean assembleRelease

# 3. Find APK
# Location: app/android/app/build/outputs/apk/release/app-release.apk
```

**Verify APK:**
```bash
# Check signing
apksigner verify --print-certs app-release.apk

# Test install
adb install app-release.apk
```

## Deploying Web Version

### Static Export

```bash
cd app

# 1. Build WASM core
cd ..
powershell -File scripts/build-wasm.ps1  # Windows
bash scripts/build-wasm.sh                # macOS/Linux

# 2. Export web bundle
cd app
npx expo export --platform web --output-dir ../web-dist

# 3. Deploy to hosting
# See platform-specific instructions below
```

### Cloudflare Pages

```bash
# Install Wrangler
npm install -g wrangler

# Login
wrangler login

# Deploy
cd app
npx expo export --platform web
wrangler pages deploy dist --project-name quickpay-qr
```

### Netlify

```bash
# Install Netlify CLI
npm install -g netlify-cli

# Login
netlify login

# Deploy
cd app
npx expo export --platform web
netlify deploy --prod --dir=dist
```

### Vercel

```bash
# Install Vercel CLI
npm install -g vercel

# Deploy
cd app
npx expo export --platform web
vercel --prod
```

## Creating GitHub Release

### 1. Tag the Release

```bash
# Create annotated tag
git tag -a v1.x.x -m "Release v1.x.x"

# Push tag
git push origin v1.x.x
```

### 2. Create Release on GitHub

1. Go to: https://github.com/YOUR_USERNAME/quick-pay/releases/new
2. Select tag: `v1.x.x`
3. Release title: `Version 1.x.x`
4. Description: Copy from CHANGELOG.md
5. Attach files:
   - `app-release.apk` (renamed to `QuickPayQR-v1.x.x.apk`)
   - Optionally: `app-release.aab` for Play Store
6. Check "Create a discussion for this release" if major version
7. Click "Publish release"

**Release Description Template:**
```markdown
## What's New

- 🎉 New feature 1
- ✨ New feature 2
- 🐛 Fixed bug 1
- 📝 Documentation updates

See [CHANGELOG.md](https://github.com/YOUR_USERNAME/quick-pay/blob/main/CHANGELOG.md) for full details.

## Downloads

**Android:**
- [QuickPayQR-v1.x.x.apk](link) - Install directly on your device

**Web:**
- [https://quick-pay-v1.mohdhamzarehman.workers.dev](https://quick-pay-v1.mohdhamzarehman.workers.dev)

## Installation

### Android
1. Download the APK file
2. Allow "Install unknown apps" when prompted
3. Install and open

### Upgrading from Previous Version
- Your data is preserved automatically
- Just install the new APK over the old one

## Verification

**APK Signature (SHA-256):**
```
[Run: apksigner verify --print-certs QuickPayQR-v1.x.x.apk]
```

## What's Next

See our [roadmap](https://github.com/YOUR_USERNAME/quick-pay/issues?q=is%3Aopen+is%3Aissue+label%3Aenhancement) for upcoming features.

Report bugs: [GitHub Issues](https://github.com/YOUR_USERNAME/quick-pay/issues)
```

## Post-Release Tasks

- [ ] Announce on:
  - GitHub Discussions
  - Project website (if any)
  - Social media (if any)
- [ ] Monitor issue tracker for bug reports
- [ ] Update documentation if needed
- [ ] Start planning next release

## Version Numbering

We follow [Semantic Versioning](https://semver.org/):

**Format:** `MAJOR.MINOR.PATCH`

- **MAJOR:** Breaking changes (e.g., `1.0.0` → `2.0.0`)
- **MINOR:** New features, backward compatible (e.g., `1.0.0` → `1.1.0`)
- **PATCH:** Bug fixes, backward compatible (e.g., `1.0.0` → `1.0.1`)

**Examples:**
- `1.0.0` - Initial public release
- `1.1.0` - Added Upload from Gallery feature
- `1.1.1` - Fixed QR decode crash
- `2.0.0` - Rewrote encryption system (breaking change)

## Release Schedule

**Current:** No fixed schedule, release when ready

**Proposed:**
- **Patch releases:** As needed for critical bugs
- **Minor releases:** Every 2-4 weeks with new features
- **Major releases:** Every 6-12 months

## Hotfix Process

For critical bugs in production:

1. Create hotfix branch from release tag:
   ```bash
   git checkout -b hotfix/v1.0.1 v1.0.0
   ```

2. Fix the bug and test thoroughly

3. Update version and CHANGELOG

4. Merge to main and tag:
   ```bash
   git checkout main
   git merge hotfix/v1.0.1
   git tag -a v1.0.1 -m "Hotfix v1.0.1"
   git push origin main --tags
   ```

5. Build and release following normal process

6. Delete hotfix branch:
   ```bash
   git branch -d hotfix/v1.0.1
   ```

## Rollback Procedure

If a release has critical issues:

1. **Immediate:** Remove APK from GitHub release (mark as pre-release)
2. **Communication:** Post notice on GitHub and other channels
3. **Fix:** Create hotfix following process above
4. **Test:** Extra thorough testing before re-release
5. **Document:** Add to CHANGELOG under "Known Issues" section

## Release Checklist Summary

```markdown
## Release Checklist for v1.x.x

### Pre-Release
- [ ] All tests pass
- [ ] Code merged to main
- [ ] Version bumped
- [ ] CHANGELOG updated
- [ ] Documentation reviewed

### Build
- [ ] Go core built (WASM + native)
- [ ] APK built and signed
- [ ] APK tested on real device
- [ ] Web bundle exported
- [ ] Signature verified

### Publish
- [ ] Git tag created and pushed
- [ ] GitHub release created
- [ ] APK uploaded
- [ ] Web deployed
- [ ] Release notes published

### Post-Release
- [ ] Announcement posted
- [ ] Issues monitored
- [ ] Next milestone planned
```

## Automated Release (Future)

**GitHub Actions workflow** (to be implemented):

```yaml
# .github/workflows/release.yml
name: Release

on:
  push:
    tags:
      - 'v*'

jobs:
  build-android:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v3
      - uses: actions/setup-go@v4
      - uses: actions/setup-java@v3
      - name: Build Go core
        run: bash scripts/build-mobile-core.sh
      - name: Build APK
        run: cd app/android && ./gradlew assembleRelease
      - name: Upload APK
        uses: actions/upload-artifact@v3
        with:
          name: app-release.apk
          path: app/android/app/build/outputs/apk/release/app-release.apk
  
  create-release:
    needs: build-android
    runs-on: ubuntu-latest
    steps:
      - uses: actions/download-artifact@v3
      - uses: softprops/action-gh-release@v1
        with:
          files: app-release.apk
```

---

**Questions?** Open an issue or discussion on GitHub.
