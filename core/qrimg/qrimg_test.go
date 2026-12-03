package qrimg

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// renderQR draws a QR code for the payload as an image with a quiet-zone margin.
func renderQR(t *testing.T, payload string, size, margin int, dark, light color.Color) image.Image {
	t.Helper()
	w, err := qrcode.NewQRCodeWriter().Encode(payload, gozxing.BarcodeFormat_QR_CODE, size, size, nil)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	qw := w.GetWidth()
	scale := size / qw
	if scale < 1 {
		scale = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, qw*scale+2*margin, qw*scale+2*margin))
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			img.Set(x, y, light)
		}
	}
	for y := 0; y < qw; y++ {
		for x := 0; x < qw; x++ {
			if w.Get(x, y) {
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.Set(margin+x*scale+dx, margin+y*scale+dy, dark)
					}
				}
			}
		}
	}
	return img
}

func pngB64(t *testing.T, img image.Image) string {
	t.Helper()
	var buf bytes.Buffer
	if err := png.Encode(&buf, img); err != nil {
		t.Fatalf("png encode: %v", err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

func jpegB64(t *testing.T, img image.Image, quality int) string {
	t.Helper()
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, img, &jpeg.Options{Quality: quality}); err != nil {
		t.Fatalf("jpeg encode: %v", err)
	}
	return base64.StdEncoding.EncodeToString(buf.Bytes())
}

// screenshot places the QR centered on a large "phone screen" with a varied
// background, like a real gallery screenshot.
func screenshot(qr image.Image, qrSize int, width, height int, bg, header color.Color) image.Image {
	img := image.NewRGBA(image.Rect(0, 0, width, height))
	off := (width - qrSize) / 2
	for y := 0; y < height; y++ {
		c := bg
		if y < height/5 || y > height*4/5 {
			c = header // status bar / bottom action area
		}
		for x := 0; x < width; x++ {
			img.Set(x, y, c)
		}
	}
	// white card behind the QR (quiet zone)
	for y := off - 24; y < off+qrSize+24; y++ {
		for x := off - 24; x < off+qrSize+24; x++ {
			if x >= 0 && y >= 0 && x < width && y < height {
				img.Set(x, y, color.White)
			}
		}
	}
	// composite the QR
	b := qr.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			img.Set(off+x, off+y, qr.At(x, y))
		}
	}
	return img
}

func TestDecodeUPIQR(t *testing.T) {
	payload := "upi://pay?pa=test@bank&pn=Test%20User"
	got, err := Decode(pngB64(t, renderQR(t, payload, 300, 24, color.Black, color.White)))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != payload {
		t.Errorf("payload = %q, want %q", got, payload)
	}
}

func TestDecodeGenericQR(t *testing.T) {
	payload := "0002010123456789"
	got, err := Decode(pngB64(t, renderQR(t, payload, 300, 24, color.Black, color.White)))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != payload {
		t.Errorf("payload = %q, want %q", got, payload)
	}
}

// The real-world case: a small QR inside a large JPEG screenshot, the kind
// of image a phone gallery produces.
func TestDecodeScreenshotJPEG(t *testing.T) {
	payload := "upi://pay?pa=test@bank&pn=Test&cu=INR"
	qr := renderQR(t, payload, 300, 16, color.Black, color.White)
	shot := screenshot(qr, 300, 1080, 1920, color.RGBA{R: 28, G: 30, B: 33, A: 255}, color.RGBA{R: 235, G: 238, B: 242, A: 255})
	got, err := Decode(jpegB64(t, shot, 80))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != payload {
		t.Errorf("payload = %q, want %q", got, payload)
	}
}

// Dark-mode apps often render white QR on a dark background.
func TestDecodeInvertedQR(t *testing.T) {
	payload := "upi://pay?pa=test@bank&pn=Dark"
	qr := renderQR(t, payload, 300, 24, color.White, color.Black)
	shot := screenshot(qr, 348, 1080, 1920, color.RGBA{R: 20, G: 20, B: 20, A: 255}, color.RGBA{R: 40, G: 40, B: 40, A: 255})
	got, err := Decode(jpegB64(t, shot, 85))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != payload {
		t.Errorf("payload = %q, want %q", got, payload)
	}
}

// Harsher variant: QR occupies a small fraction of a 1440x3040 "phone"
// screenshot, sits on a colored card, and the image is heavily compressed.
func TestDecodeSmallQRBigScreenshot(t *testing.T) {
	payload := "upi://pay?pa=small@bank&pn=Small&cu=INR&am=10.00"
	qr := renderQR(t, payload, 260, 12, color.Black, color.White)
	qrSize := 260
	shot := image.NewRGBA(image.Rect(0, 0, 1440, 3040))
	card := color.RGBA{R: 232, G: 245, B: 233, A: 255}
	for y := 0; y < 3040; y++ {
		for x := 0; x < 1440; x++ {
			shot.Set(x, y, color.RGBA{R: 250, G: 250, B: 250, A: 255})
		}
	}
	off := (1440 - qrSize) / 2
	for y := off - 40; y < off+qrSize+40; y++ {
		for x := off - 40; x < off+qrSize+40; x++ {
			if x >= 0 && y >= 0 && x < 1440 && y < 3040 {
				shot.Set(x, y, card)
			}
		}
	}
	b := qr.Bounds()
	for y := b.Min.Y; y < b.Max.Y; y++ {
		for x := b.Min.X; x < b.Max.X; x++ {
			shot.Set(off+x, off+y, qr.At(x, y))
		}
	}
	got, err := Decode(jpegB64(t, shot, 60))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != payload {
		t.Errorf("payload = %q, want %q", got, payload)
	}
}

func TestDecodeNoQR(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 100, 100))
	_, err := Decode(pngB64(t, img))
	if err == nil {
		t.Fatal("expected error for plain white image, got none")
	}
}

func TestDecodeInvalidBase64(t *testing.T) {
	if _, err := Decode("!!!not base64!!!"); err == nil {
		t.Fatal("expected error for invalid base64, got none")
	}
}

func TestDecodeGarbageBytes(t *testing.T) {
	if _, err := Decode(base64.StdEncoding.EncodeToString([]byte("not an image"))); err == nil {
		t.Fatal("expected error for garbage bytes, got none")
	}
}
