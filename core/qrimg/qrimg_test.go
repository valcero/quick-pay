package qrimg

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/color"
	"image/png"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// renderQR draws a QR code for the payload as a PNG image with a white margin,
// the way a screenshot of a receive-QR looks.
func renderQR(t *testing.T, payload string, size, margin int) image.Image {
	t.Helper()
	w, err := qrcode.NewQRCodeWriter().Encode(payload, gozxing.BarcodeFormat_QR_CODE, size, size, nil)
	if err != nil {
		t.Fatalf("encode: %v", err)
	}
	scale := size / w.GetWidth()
	if scale < 1 {
		scale = 1
	}
	img := image.NewRGBA(image.Rect(0, 0, w.GetWidth()*scale+2*margin, w.GetHeight()*scale+2*margin))
	for y := 0; y < img.Bounds().Dy(); y++ {
		for x := 0; x < img.Bounds().Dx(); x++ {
			img.Set(x, y, color.White)
		}
	}
	for y := 0; y < w.GetHeight(); y++ {
		for x := 0; x < w.GetWidth(); x++ {
			if w.Get(x, y) {
				for dy := 0; dy < scale; dy++ {
					for dx := 0; dx < scale; dx++ {
						img.Set(margin+x*scale+dx, margin+y*scale+dy, color.Black)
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

func TestDecodeUPIQR(t *testing.T) {
	payload := "upi://pay?pa=test@bank&pn=Test%20User"
	got, err := Decode(pngB64(t, renderQR(t, payload, 300, 24)))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if got != payload {
		t.Errorf("payload = %q, want %q", got, payload)
	}
}

func TestDecodeGenericQR(t *testing.T) {
	payload := "0002010123456789" // plain text without EMV structure
	got, err := Decode(pngB64(t, renderQR(t, payload, 300, 24)))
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
