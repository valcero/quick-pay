# Test QR Codes for Upload Feature

Use these QR codes to test the Upload from Gallery feature.

## Method 1: Generate and Save to Device

### Test UPI QR
**Payload:** `upi://pay?pa=testmerchant@okbank&pn=Test%20Merchant`

**Steps:**
1. Visit https://www.qr-code-generator.com/
2. Select "Text" mode
3. Paste the UPI string above
4. Download the QR as PNG
5. Transfer to your Android device (email, airdrop, USB, Google Photos)
6. OR display on your computer screen and screenshot from the phone

### Test EMV QR (Merchant)
**Payload:** 
```
00020101021229370016A000000333010102060480007100520454995303356540510.005802IN5913Test Merchant6009Bangalore62070803INV16304B682
```

Same steps as above.

### Test Generic QR
**Payload:** `https://quickpay.example.com/pay/xyz123`

A simple URL-based payment link (treated as generic QR).

## Method 2: Use Existing Screenshots

If you already have UPI QR screenshots in your phone's gallery (from payment apps like PhonePe, GPay, Paytm), use those for testing. The app will decode them correctly.

## Method 3: Create QR with Go Script

From the project root, run:

```powershell
cd C:\Users\mohdh\Documents\quick-pay

# Create a simple Go script to generate a QR PNG
@"
package main

import (
    "encoding/base64"
    "image/png"
    "os"
    "github.com/makiuchi-d/gozxing"
    "github.com/makiuchi-d/gozxing/qrcode"
)

func main() {
    payload := "upi://pay?pa=testuser@bank&pn=Test%20User"
    writer := qrcode.NewQRCodeWriter()
    matrix, _ := writer.Encode(payload, gozxing.BarcodeFormat_QR_CODE, 300, 300, nil)
    
    img := matrix // BitMatrix implements image.Image
    f, _ := os.Create("test-qr.png")
    defer f.Close()
    png.Encode(f, img)
}
"@ | Out-File -Encoding UTF8 gen-qr.go

# Run it
go run gen-qr.go

# Transfer test-qr.png to your Android device
```

## Method 4: Display and Screenshot

**Easiest for quick testing:**

1. Open this QR in a browser on your computer: https://chart.googleapis.com/chart?cht=qr&chs=400x400&chl=upi://pay?pa=test@bank%26pn=Test%20User

2. Take a photo of your computer screen with your phone's camera

3. That photo becomes your test image

## Expected Results

| QR Type | Expected Parsing |
|---------|-----------------|
| UPI (`upi://pay?pa=...`) | Kind: `upi`, Shows VPA, allows naming |
| EMV (`000201...`) | Kind: `emv`, Shows "Merchant QR", CRC validated |
| URL or other text | Kind: `generic`, Warning: "Format not recognised" |
| No QR in image | Error: "no QR code found in the image" |

## Test Cases to Capture

1. **Valid UPI QR** → Success preview with VPA shown
2. **Valid EMV QR** → Success preview with "Merchant QR" label
3. **Photo without QR** (e.g., selfie) → Error message
4. **Blurry QR** → Either decodes successfully or shows error (depends on quality)
5. **Multiple QRs in one image** → Decodes the first one found
6. **Very small QR** → May fail with "no QR code found"

## Real-World Test

For the most realistic test:
1. Open any UPI payment app (PhonePe, GPay, etc.)
2. Go to your "Receive Money" or profile QR section
3. Screenshot your actual payment QR
4. Use that screenshot in the Upload flow
5. Verify your actual UPI ID gets parsed correctly

**Warning:** Don't commit real payment screenshots to the repo. Use test data only for documentation.

## Sample QR Images (ASCII Art)

```
████ ▄▄▄▄▄ █▀█ █▄▀▄▄█ ▄▄▄▄▄ ████
████ █   █ █▀▀▀█ █ ▀█ █   █ ████
████ █▄▄▄█ █▀ █▀▄█ ▄█ █▄▄▄█ ████
████▄▄▄▄▄▄▄█▄▀ ▀▄█ ▀▄█▄▄▄▄▄▄████
████ ▄▀▀█ ▄  ▀▀▄▄ ▀▄▄▄▄▀ ▀▄▀████
████▀▄▄ ▀▀▄▄▄▀▀██▀█▄▀██▄▄ ▀▀████
████ ▄█▀█▀▄ ▄▄▀▄█  █▄ ▀█▀▀▄ ████
████▄███▄█▄█ █ ▀▄█▀█ ▄▄▄ ▀▄▀████
████ ▄▄▄▄▄ █▄█  ▀█ ▄ █▄█ ██▀████
████ █   █ █ █▄▀███▀▄▄▄▄▄█▄▀████
████ █▄▄▄█ █ ▀▀▀█ ▀▄█▀▀█ █ █████
████▄▄▄▄▄▄▄█▄█▄▄███▄▄▄█▄██▄▄████
```
*UPI QR for `upi://pay?pa=test@bank&pn=Test%20User`*

Scan or screenshot the actual QR from online generators for testing.
