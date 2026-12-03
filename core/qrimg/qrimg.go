// Package qrimg decodes the first QR code found in a JPEG, PNG or WebP image
// supplied as a standard base64-encoded string (no data-URL prefix).
package qrimg

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image"
	_ "image/jpeg"
	_ "image/png"

	_ "golang.org/x/image/webp"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/qrcode"
)

// Decode returns the raw text content of the first QR code found in the image.
// The image must be provided as a standard base64-encoded string (no data-URI prefix).
// Returns an error if the image cannot be decoded or no QR code is found.
func Decode(base64Image string) (string, error) {
	raw, err := base64.StdEncoding.DecodeString(base64Image)
	if err != nil {
		// also accept URL-safe base64
		raw, err = base64.URLEncoding.DecodeString(base64Image)
		if err != nil {
			return "", fmt.Errorf("image is not valid base64: %w", err)
		}
	}

	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return "", fmt.Errorf("image format not recognised: %w", err)
	}

	bmp, err := gozxing.NewBinaryBitmapFromImage(img)
	if err != nil {
		return "", fmt.Errorf("could not process image: %w", err)
	}

	reader := qrcode.NewQRCodeReader()
	result, err := reader.Decode(bmp, nil)
	if err != nil {
		return "", fmt.Errorf("no QR code found in the image")
	}

	return result.GetText(), nil
}
