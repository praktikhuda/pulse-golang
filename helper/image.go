package helper

import (
	"bytes"
	"strings"

	"github.com/chai2010/webp"
	"github.com/disintegration/imaging"
)

// IsImageMimeType mengecek apakah mime-type merupakan gambar
func IsImageMimeType(mime string) bool {
	lower := strings.ToLower(mime)
	return strings.HasPrefix(lower, "image/") && !strings.Contains(lower, "svg")
}

// ProcessImageVariants mengonversi gambar menjadi varian Thumbnail (100x100 WebP) dan Preview (500x500 WebP)
func ProcessImageVariants(inputBytes []byte) (thumbBytes, previewBytes []byte, isImage bool, err error) {
	reader := bytes.NewReader(inputBytes)
	img, err := imaging.Decode(reader, imaging.AutoOrientation(true))
	if err != nil {
		// Bukan format gambar yang bisa diproses (misal dokumen PDF/Word)
		return nil, nil, false, nil
	}

	// 1. Generate Thumbnail: 100 x 100 px (Cropped center & scaled)
	thumbImg := imaging.Thumbnail(img, 100, 100, imaging.Lanczos)
	var thumbBuf bytes.Buffer
	err = webp.Encode(&thumbBuf, thumbImg, &webp.Options{Quality: 80})
	if err != nil {
		return nil, nil, true, err
	}

	// 2. Generate Preview: Maksimal 500 x 500 px (Preserve aspect ratio)
	previewImg := imaging.Fit(img, 500, 500, imaging.Lanczos)
	var previewBuf bytes.Buffer
	err = webp.Encode(&previewBuf, previewImg, &webp.Options{Quality: 80})
	if err != nil {
		return nil, nil, true, err
	}

	return thumbBuf.Bytes(), previewBuf.Bytes(), true, nil
}