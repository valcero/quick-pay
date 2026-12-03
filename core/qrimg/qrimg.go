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
//
// Screenshots of payment QRs are usually full-screen phone captures where the
// code is small relative to the image, surrounded by varied UI. A single
// binarization pass misses those, so decoding is attempted with both the
// adaptive (hybrid) and global-histogram binarizers, and the luminance source
// is also inverted to catch white-on-dark QR renderings.
func Decode(base64Image string) (string, error) {
	img, err := decodeImage(base64Image)
	if err != nil {
		return "", err
	}

	var lastErr error = fmt.Errorf("couldn't find a QR code in that image — try a clearer screenshot where the QR is large and unobstructed")
	tryPlain := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER: true,
	}
	tryPure := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_TRY_HARDER:   true,
		gozxing.DecodeHintType_PURE_BARCODE: true,
	}
	for _, src := range candidateSources(img) {
		for _, bin := range []func(gozxing.LuminanceSource) gozxing.Binarizer{
			gozxing.NewHybridBinarizer,
			gozxing.NewGlobalHistgramBinarizer,
		} {
			bmp, err := gozxing.NewBinaryBitmap(bin(src))
			if err != nil {
				continue
			}
			for _, hints := range []map[gozxing.DecodeHintType]interface{}{tryPlain, tryPure} {
				result, err := qrcode.NewQRCodeReader().Decode(bmp, hints)
				if err == nil {
					return result.GetText(), nil
				}
				lastErr = err
			}
		}
	}
	return "", lastErr
}

// candidateSources returns the image's luminance at several scales, each also
// inverted to catch white-on-dark QR renderings. Screenshots are often very
// large (1080x2400+) where hybrid binarization windowing behaves poorly, so
// the image is also re-scaled to 1200 and 600 px on the longest edge.
func candidateSources(img image.Image) []gozxing.LuminanceSource {
	add := func(i image.Image) []gozxing.LuminanceSource {
		s := gozxing.NewLuminanceSourceFromImage(i)
		return []gozxing.LuminanceSource{s, s.Invert()}
	}
	sources := add(img)
	for _, max := range []int{1200, 600} {
		sources = append(sources, add(scaleToMax(img, max))...)
	}
	return sources
}

// scaleToMax resizes img so its longest edge is at most max, using
// nearest-neighbor sampling (fast, and adequate for QR detection).
func scaleToMax(img image.Image, max int) image.Image {
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	longest := w
	ratio := float64(h) / float64(w)
	if h > w {
		longest = h
		ratio = float64(w) / float64(h)
	}
	if longest <= max {
		return img
	}
	newLong := max
	newShort := int(float64(newLong) * ratio)
	if newShort < 1 {
		newShort = 1
	}
	var nw, nh int
	if w >= h {
		nw, nh = newLong, newShort
	} else {
		nw, nh = newShort, newLong
	}

	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	for y := 0; y < nh; y++ {
		sy := b.Min.Y + y*h/nh
		for x := 0; x < nw; x++ {
			sx := b.Min.X + x*w/nw
			dst.Set(x, y, img.At(sx, sy))
		}
	}
	return dst
}

func decodeImage(base64Image string) (image.Image, error) {
	raw, err := base64.StdEncoding.DecodeString(base64Image)
	if err != nil {
		// also accept URL-safe base64
		raw, err = base64.URLEncoding.DecodeString(base64Image)
		if err != nil {
			return nil, fmt.Errorf("image is not valid base64: %w", err)
		}
	}
	img, _, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("image format not recognised: %w", err)
	}
	return img, nil
}
