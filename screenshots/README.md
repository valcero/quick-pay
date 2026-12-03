# QuickPay QR Screenshots

This directory contains screenshots showing the Upload from Gallery feature.

## Screenshot Checklist

To document the new Upload feature, capture these screens:

### 1. Setup Screen - Tab Selection
**Filename:** `01-setup-tabs.png`

Shows the Setup screen with two tabs:
- **Scan** tab (active by default)
- **Upload** tab (new feature)

The title should read "add your QR."

---

### 2. Upload Tab - Initial State
**Filename:** `02-upload-initial.png`

Shows the Upload tab selected with:
- Hint text: "Pick a screenshot of your QR from your gallery."
- Button: "Choose from gallery"
- Clean, cream-colored card background

---

### 3. Upload Tab - Decoding State
**Filename:** `03-upload-decoding.png`

Shows the Upload tab while processing:
- Spinner/loading indicator
- Text: "Decoding..."
- Same card background

---

### 4. Upload Success - Preview
**Filename:** `04-upload-preview.png`

Shows the QR preview after successful decode:
- QR type indicator (e.g., "UPI · user@bank")
- Text input with the detected name (e.g., "Personal")
- Any warnings if applicable
- Button: "Save and show"
- Button: "Scan a different one"

---

### 5. Comparison - Before (Paste)
**Filename:** `05-before-paste.png` (optional, from git history)

The old Paste tab showing:
- Text input field with placeholder
- "Use this text" button

---

### 6. Mobile Upload Picker (Android)
**Filename:** `06-android-picker.png`

The Android system photo picker showing:
- Recent images
- Square crop overlay (aspect ratio 1:1)
- System UI for selecting a QR screenshot

---

### 7. Web Upload Flow
**Filename:** `07-web-upload.png`

The web version showing the Upload tab with the file picker dialog or the uploaded QR preview.

---

## How to Capture

### Android/iOS (Real Device or Emulator)
1. Run `npx expo run:android` or `npx expo run:ios`
2. Navigate to the Setup screen (tap "Add my QR" from empty state)
3. Switch to the Upload tab
4. Take screenshots at each stage

### Web (Browser)
1. Run `npx expo start --web`
2. Open in Chrome/Edge with DevTools (F12)
3. Toggle device toolbar (Ctrl+Shift+M) and select a mobile viewport (e.g., iPhone 14 Pro, Pixel 7)
4. Navigate to Setup screen and capture screenshots
5. Use browser screenshot tool or DevTools "Capture screenshot"

### Export
- Use device screenshot tools (Power + Volume Down on Android, Power + Volume Up on iOS)
- Or use `adb shell screencap -p /sdcard/screen.png && adb pull /sdcard/screen.png` for Android emulator
- For web, use browser DevTools > three-dot menu > "Capture screenshot"

## Recommended Dimensions
- Mobile: 1080×2400 or similar (portrait)
- Web: 375×812 (iPhone viewport) or 360×800 (Android viewport)
- Keep aspect ratio consistent across screenshots

## Tips
- Use a light theme for consistency with the cream background
- Capture the full screen including status bar for realism
- Annotate or add arrows if creating a tutorial
- Compress PNG files (`pngquant` or `oxipng`) before committing to keep the repo lean
