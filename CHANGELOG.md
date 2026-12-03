# Changelog

All notable changes to QuickPay QR will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.0.0/).

## [Unreleased]

### Added
- **Upload from Gallery:** New upload option to import QR codes from screenshots saved in your photo gallery
  - Native QR decoder using `gozxing` on Android (via gomobile)
  - Browser `BarcodeDetector` API on web with self-hosted zxing fallback
  - Square crop UI (1:1 aspect ratio) for precise QR selection
  - Loading state with spinner during decode
  - Clear error messages when QR is not found in image
- Added `core/qrimg` package for image-based QR decoding (JPEG, PNG, WebP)
- Added `bridge.DecodeQRImage()` function exposed to all platforms
- Added gallery/photos permission with scoped access (Android 13+/iOS)
- Comprehensive test coverage for QR image decoding (5 test cases)

### Changed
- **Replaced Paste tab with Upload tab** in Setup screen
  - Old: Manual text entry with auto-detect and "Use this text" button
  - New: "Choose from gallery" button with system photo picker
- Updated UI copy from "Scan or paste" to "Scan or upload" throughout
- Updated Setup screen comment: "Add a QR by scanning it with the camera or uploading an image from the gallery"
- Increased WASM bundle size from 4.3 MB to 6.1 MB raw (~1.7 MB gzipped) due to gozxing + image decoders
- Increased Android aar size from ~4 MB to 6.2 MB with native QR decoder

### Removed
- Paste tab and all manual text entry UI
- `TextInput` for pasted QR strings
- Debounced auto-accept logic for pasted text
- "Use this text" button

### Documentation
- Added `screenshots/` directory with capture instructions and feature comparison
- Updated README.md with Upload feature description
- Updated ARCHITECTURE.md: permissions, payload handling, UI spec, bundle size
- Added `CAPTURE_INSTRUCTIONS.md` for taking app screenshots
- Added `FEATURE_COMPARISON.md` showing before/after UI flows
- Added `SCREENS.txt` with ASCII mockups of all screen states
- Added `TEST_QR.md` with sample QR codes for testing

### Technical Details
- Dependencies added: `github.com/makiuchi-d/gozxing@v0.1.1`, `golang.org/x/image@v0.48.0`
- npm package added: `expo-image-picker` (SDK 58 compatible)
- Kotlin module updated: `AsyncFunction("decodeQRImage")` for off-thread decoding
- TypeScript `Core` interface: new `decodeQRImage(base64: string): Promise<Parsed>` method
- Web implementation uses existing `BarcodeDetector` to avoid WASM string bridge overhead
- Dev fallback throws clear error: "Image decoding is only available in the full app build"

### Verification
- ✅ All Go tests pass (`go test ./core/...`)
- ✅ TypeScript typechecks clean (`npx tsc --noEmit`)
- ✅ WASM built successfully (6.09 MB)
- ✅ Android aar built successfully (6.19 MB)
- ✅ No breaking changes to existing scan or save flows

---

## [1.0.0] - TBD

### Initial Release
- Scan QR codes with camera
- Save multiple QR profiles (UPI, EMV, generic)
- Full-screen display with brightness boost
- Profile switching with chips
- Biometric/Face ID lock (optional)
- AES-256-GCM encryption at rest
- Light and dark mode
- Cross-platform: Android, Web (iOS pending native module)
- No account, no analytics, local-first
