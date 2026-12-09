package helper

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"testing"
)

func TestProcessImageVariants(t *testing.T) {
	// Buat gambar buatan (200x200 px solid blue)
	img := image.NewRGBA(image.Rect(0, 0, 200, 200))
	for x := 0; x < 200; x++ {
		for y := 0; y < 200; y++ {
			img.Set(x, y, color.RGBA{0, 100, 255, 255})
		}
	}

	var buf bytes.Buffer
	err := png.Encode(&buf, img)
	if err != nil {
		t.Fatalf("png encode failed: %v", err)
	}

	thumb, preview, isImage, err := ProcessImageVariants(buf.Bytes())
	if err != nil {
		t.Fatalf("ProcessImageVariants error: %v", err)
	}

	if !isImage {
		t.Errorf("expected isImage = true, got false")
	}

	if len(thumb) == 0 {
		t.Errorf("expected thumb bytes > 0")
	}

	if len(preview) == 0 {
		t.Errorf("expected preview bytes > 0")
	}
}