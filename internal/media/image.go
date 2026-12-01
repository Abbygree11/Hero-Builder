// Package media prepares bounded raster images for private character storage.
// It performs no network, filesystem, database or authorization operations.
package media

import (
	"bytes"
	"errors"
	"image"
	"image/draw"
	"image/jpeg"
	"image/png"
)

const (
	MaxImageBytes = 8 << 20
	MaxDimension  = 4096
	MaxPixels     = 8 << 20
)

var ErrInvalidImage = errors.New("invalid or oversized character image")

type Raster struct {
	Bytes  []byte
	MIME   string
	Width  int
	Height int
}

type limitedBuffer struct {
	bytes.Buffer
}

func (b *limitedBuffer) Write(p []byte) (int, error) {
	if len(p) > MaxImageBytes-b.Len() {
		return 0, ErrInvalidImage
	}
	return b.Buffer.Write(p)
}

func allowedDimensions(w, h int) bool {
	return w > 0 && h > 0 && w <= MaxDimension && h <= MaxDimension && w <= MaxPixels/h
}

// NormalizeRaster recognizes the actual bytes, checks dimensions before pixel
// allocation, fully decodes and re-encodes only JPEG/PNG. No original metadata,
// trailing bytes, filename or client MIME are returned. PNG alpha is preserved.
func NormalizeRaster(data []byte) (Raster, error) {
	if len(data) == 0 || len(data) > MaxImageBytes {
		return Raster{}, ErrInvalidImage
	}
	conf, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || (format != "jpeg" && format != "png") || !allowedDimensions(conf.Width, conf.Height) {
		return Raster{}, ErrInvalidImage
	}
	src, decoded, err := image.Decode(bytes.NewReader(data))
	if err != nil || decoded != format || src.Bounds().Dx() != conf.Width || src.Bounds().Dy() != conf.Height {
		return Raster{}, ErrInvalidImage
	}
	// Strip container-specific representation and metadata; keep only pixels.
	pixels := image.NewNRGBA(image.Rect(0, 0, conf.Width, conf.Height))
	draw.Draw(pixels, pixels.Bounds(), src, src.Bounds().Min, draw.Src)
	var out limitedBuffer
	mime := "image/png"
	if format == "jpeg" {
		mime = "image/jpeg"
		err = jpeg.Encode(&out, pixels, &jpeg.Options{Quality: 90})
	} else {
		err = png.Encode(&out, pixels)
	}
	if err != nil || out.Len() == 0 || out.Len() > MaxImageBytes {
		return Raster{}, ErrInvalidImage
	}
	return Raster{Bytes: out.Bytes(), MIME: mime, Width: conf.Width, Height: conf.Height}, nil
}
