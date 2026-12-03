# Feature Comparison: Paste → Upload

## Before: Paste Tab

```
┌─────────────────────────────────┐
│  add your QR.                   │
│                                 │
│  ┌──────┐ ┌───────┐             │
│  │ Scan │ │ Paste │  ← tabs    │
│  └──────┘ └───────┘             │
│                                 │
│  ┌─────────────────────────┐   │
│  │ upi://pay?pa=you@bank…  │   │ ← text input
│  │                         │   │   (multiline)
│  │                         │   │
│  └─────────────────────────┘   │
│                                 │
│  [ Use this text ]  ← appears  │
│                      when text │
│                      is entered│
│  [ Cancel ]                     │
└─────────────────────────────────┘

User flow:
1. Tap Paste tab
2. Type or paste UPI string manually
3. Wait 600ms (auto-accept) OR tap "Use this text"
4. Preview → Save
```

## After: Upload Tab

```
┌─────────────────────────────────┐
│  add your QR.                   │
│                                 │
│  ┌──────┐ ┌────────┐            │
│  │ Scan │ │ Upload │  ← tabs   │
│  └──────┘ └────────┘            │
│                                 │
│  ┌─────────────────────────┐   │
│  │  Pick a screenshot of   │   │
│  │  your QR from your      │   │ ← hint text
│  │  gallery.               │   │
│  │                         │   │
│  │  [ Choose from gallery ]│   │ ← button
│  │                         │   │
│  └─────────────────────────┘   │
│                                 │
│  [ Cancel ]                     │
└─────────────────────────────────┘

User flow:
1. Tap Upload tab
2. Tap "Choose from gallery"
3. System picker opens (scoped access, no broad permission)
4. Select image with square crop
5. Spinner shows "Decoding..."
6. Preview → Save
```

## During Decode

```
┌─────────────────────────────────┐
│  add your QR.                   │
│                                 │
│  ┌──────┐ ┌────────┐            │
│  │ Scan │ │ Upload │            │
│  └──────┘ └────────┘            │
│                                 │
│  ┌─────────────────────────┐   │
│  │  Pick a screenshot of   │   │
│  │  your QR from your      │   │
│  │  gallery.               │   │
│  │                         │   │
│  │        ◉ ← spinner      │   │
│  │     Decoding...         │   │
│  │                         │   │
│  └─────────────────────────┘   │
│                                 │
│  [ Cancel ]                     │
└─────────────────────────────────┘
```

## After Successful Decode (Same for Both Scan and Upload)

```
┌─────────────────────────────────┐
│  looks good.                    │ ← title changes
│                                 │
│  ┌─────────────────────────┐   │
│  │  UPI · user@bank        │   │ ← detected type
│  │                         │   │
│  │  ┌───────────────────┐  │   │
│  │  │ Personal          │  │   │ ← editable name
│  │  └───────────────────┘  │   │
│  │                         │   │
│  │  ⚠️ This QR has a fixed │   │ ← warnings (if any)
│  │  amount. Payers cannot  │   │
│  │  change it.             │   │
│  └─────────────────────────┘   │
│                                 │
│  [ Save and show ]              │
│  [ Scan a different one ]       │
│  [ Cancel ]                     │
└─────────────────────────────────┘
```

## Key Differences

| Aspect | Before (Paste) | After (Upload) |
|--------|---------------|----------------|
| **Input method** | Manual text entry | Image picker (system UI) |
| **User action** | Type/paste string | Tap button → pick image |
| **Validation** | Instant (on each keystroke) | After decode completes |
| **Error handling** | Shown immediately | Shown after decode attempt |
| **Platform support** | All platforms equally | Native: Go decoder<br>Web: BarcodeDetector<br>Expo Go: disabled |
| **Permissions** | None | Gallery access (scoped, Android 13+/iOS) |
| **UX complexity** | High (requires knowing UPI format) | Low (just pick a screenshot) |
| **Common use case** | Rare (who types a UPI string?) | Common (screenshots are everywhere) |

## Technical Implementation

### Before (Paste)
- React `TextInput` component
- `useState` for text value
- `useEffect` with 600ms debounce for auto-accept
- Manual "Use this text" button for unrecognized formats
- Direct call to `core.parseQR(text)`

### After (Upload)
- `expo-image-picker` with `launchImageLibraryAsync`
- Square crop (`aspect: [1, 1]`)
- `base64: true` to get image data
- Async call to `core.decodeQRImage(base64)`
  - **Web:** BarcodeDetector (native or ponyfill) → parseQR for validation
  - **Native:** Go gozxing decoder in native module → parseQR
  - **Fallback:** Throws clear error
- Loading state with ActivityIndicator

## Migration Path (None Required for Users)

This is a straight replacement. No data migration needed. Users who never used Paste won't notice. Users who did use Paste (rare) now upload screenshots instead.

## Accessibility Notes

- Button has accessible label: "Choose from gallery"
- Loading state announced by screen reader: "Decoding..."
- Error messages shown as plain text (readable by screen readers)
- No color-only indicators (uses text + icons)
