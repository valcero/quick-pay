# How to Capture Screenshots

Android Studio has been launched with the QuickPay QR project.

## Step 1: Wait for Gradle Sync
- Android Studio will sync the project (may take 2-5 minutes on first launch)
- Watch the bottom status bar for "Gradle sync finished"

## Step 2: Start the App

### Option A: Using Android Studio (Recommended)
1. Wait for sync to complete
2. Connect a physical Android device OR start an Android emulator:
   - **Emulator:** Tools → Device Manager → Create Device → Pick Pixel 7 or similar → Download system image → Finish
3. Click the green **Run** button (▶️) in the toolbar
4. Select your device from the dropdown
5. Wait for the app to build and install (~2-3 minutes first time)

### Option B: Using Expo CLI (Faster for Development)
1. Open a new terminal in `C:\Users\mohdh\Documents\quick-pay\app`
2. Run: `npx expo run:android`
3. The app will build and launch on a connected device/emulator

## Step 3: Navigate to Setup Screen
1. The app will open to the empty state (no QRs saved yet)
2. Tap **"Add my QR"** button
3. You'll see the Setup screen with **Scan** and **Upload** tabs

## Step 4: Capture Screenshots

### On Physical Device
1. Navigate through the Upload flow
2. Take screenshots using device buttons:
   - Most Android: **Power + Volume Down** simultaneously
3. Screenshots save to `/Pictures/Screenshots/`
4. Transfer via USB or Google Photos

### On Emulator (Best Quality)
1. Navigate to the Upload tab
2. Use Android Studio's screenshot tool:
   - **Method 1:** Click the **Camera** icon in the emulator toolbar (right side)
   - **Method 2:** `Ctrl+S` while emulator window is focused
3. Screenshots save with a dialog showing the path
4. Recommended: Save to `C:\Users\mohdh\Documents\quick-pay\screenshots\`

### Using ADB (Command Line)
```powershell
# Take screenshot
adb shell screencap -p /sdcard/screen.png
adb pull /sdcard/screen.png "C:\Users\mohdh\Documents\quick-pay\screenshots\01-setup-tabs.png"
adb shell rm /sdcard/screen.png
```

## Step 5: Screenshot Checklist

Capture these screens in order:

### 1. `01-setup-scan-tab.png`
- Setup screen with **Scan** tab selected
- Shows camera view or permission prompt

### 2. `02-setup-upload-tab.png`
- Setup screen with **Upload** tab selected
- Shows "Pick a screenshot..." text and "Choose from gallery" button

### 3. `03-upload-picker.png`
- After tapping "Choose from gallery"
- System photo picker showing recent images
- **Note:** You'll need a QR screenshot in the gallery first. Use this test UPI:
  ```
  upi://pay?pa=test@bank&pn=Test%20User
  ```
  - Generate at: https://www.qr-code-generator.com/
  - Save to device
  - Or scan this from another device and screenshot it

### 4. `04-upload-crop.png` (if shown by system)
- Square crop UI (1:1 aspect ratio)
- Overlay guides showing the crop area

### 5. `05-upload-decoding.png`
- Right after selecting image
- Spinner with "Decoding..." text
- **Timing tip:** Use emulator and take screenshot quickly after selection

### 6. `06-upload-preview.png`
- After successful decode
- Shows:
  - "looks good." title
  - QR type info (e.g., "UPI · test@bank")
  - Name input field with detected name
  - "Save and show" button

### 7. `07-upload-error.png`
- Select an image with no QR code (e.g., a photo of a person)
- Shows error message: "no QR code found in the image"

## Step 6: Test the Full Flow

1. **Upload a valid QR:**
   - Tap Upload tab
   - Choose a QR screenshot
   - Edit the name if needed
   - Tap "Save and show"
   - Verify it displays full-screen with brightness at 100%

2. **Test error handling:**
   - Tap "Add my QR" again
   - Switch to Upload
   - Choose a non-QR image
   - Verify error message appears

## Troubleshooting

### App won't build
- **Missing NDK:** Tools → SDK Manager → SDK Tools → Check "NDK" → Apply
- **JDK issue:** File → Project Structure → Set JDK location to `C:\Program Files\Android\Android Studio\jbr`
- **Gradle version:** Update gradle wrapper if prompted

### Native module error
If you see "QuickPayCore module not found":
- The aar is already built at `app/modules/quickpay-core/android/libs/quickpaycore.aar`
- Run from project root: `powershell -File scripts/build-mobile-core.ps1`
- Or use the TS fallback for now (shows warning in app)

### Gallery picker doesn't show images
- Grant storage permission: Settings → Apps → QuickPay QR → Permissions → Photos
- On Android 13+, permission is scoped (no manual grant needed)

### Screenshots are low quality
- Emulator: Use high-DPI skin (Pixel 7 Pro has good resolution)
- Or use: `adb shell screencap -p | Out-File -Encoding byte screenshot.png`

## After Capturing

1. Move all screenshots to `screenshots/` directory
2. Name them according to the checklist (01, 02, 03...)
3. Optional: Compress PNG files to reduce size:
   ```powershell
   # Using pngquant (install first)
   pngquant --quality 70-85 *.png --ext -compressed.png
   ```
4. Update `screenshots/README.md` with actual filenames
5. Commit to git

## Quick Reference

| Action | Shortcut |
|--------|----------|
| Run app | `Shift+F10` or click ▶️ |
| Emulator screenshot | `Ctrl+S` or Camera icon |
| Device screenshot | Power + Volume Down |
| Pull via ADB | `adb pull /sdcard/screen.png` |
| Open Device Manager | `Tools → Device Manager` |
| Restart adb | `adb kill-server && adb start-server` |
