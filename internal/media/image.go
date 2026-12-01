// Package media prepares bounded raster images for private character storage.
// It performs no network, filesystem, database or authorization operations.
package media

import (
	"bytes"
	"errors"
	"image"
	"image/color"
	"image/draw"
	"image/jpeg"
	"image/png"
)

const (
	MaxImageBytes  = 8 << 20
	MaxDimension   = 4096
	MaxPixels      = 8 << 20
	PortraitSide   = 1024
	AttachmentSide = 2048
	JPEGQuality    = 82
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

// NormalizeRaster uses the descriptive-image profile.
func NormalizeRaster(data []byte) (Raster, error) {
	return NormalizeRasterFor(data, AttachmentSide)
}

// NormalizeRasterFor validates the actual input before allocation and fits it
// without upscaling. Only the resulting pixels are stored; PNG alpha survives.
func NormalizeRasterFor(data []byte, maxSide int) (Raster, error) {
	if maxSide != PortraitSide && maxSide != AttachmentSide {
		return Raster{}, ErrInvalidImage
	}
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
	pixels := fitRaster(src, maxSide)
	var out limitedBuffer
	mime := "image/png"
	if format == "jpeg" {
		mime = "image/jpeg"
		err = jpeg.Encode(&out, pixels, &jpeg.Options{Quality: JPEGQuality})
	} else {
		encoder := png.Encoder{CompressionLevel: png.BestCompression}
		err = encoder.Encode(&out, pixels)
	}
	if err != nil || out.Len() == 0 || out.Len() > MaxImageBytes {
		return Raster{}, ErrInvalidImage
	}
	return Raster{Bytes: out.Bytes(), MIME: mime, Width: pixels.Bounds().Dx(), Height: pixels.Bounds().Dy()}, nil
}

func fittedSize(w, h, limit int) (int, int) {
	if w <= limit && h <= limit {
		return w, h
	}
	if w >= h {
		return limit, max(1, (h*limit+w/2)/w)
	}
	return max(1, (w*limit+h/2)/h), limit
}

// Area-weighted box reduction integrates premultiplied RGBA over each output
// pixel. Integer overlap weights make edges consistent and avoid dark halos
// around transparent pixels. All input dimensions were bounded before decode.
func fitRaster(src image.Image, limit int) *image.NRGBA {
	b := src.Bounds()
	sw, sh := b.Dx(), b.Dy()
	w, h := fittedSize(sw, sh, limit)
	out := image.NewNRGBA(image.Rect(0, 0, w, h))
	if w == sw && h == sh {
		draw.Draw(out, out.Bounds(), src, b.Min, draw.Src)
		return out
	}
	area := uint64(sw * sh)
	for y := 0; y < h; y++ {
		top, bottom := y*sh, (y+1)*sh
		for x := 0; x < w; x++ {
			left, right := x*sw, (x+1)*sw
			var r, g, blue, a uint64
			for sy := top / h; sy*h < bottom; sy++ {
				wy := min(bottom, (sy+1)*h) - max(top, sy*h)
				for sx := left / w; sx*w < right; sx++ {
					wx := min(right, (sx+1)*w) - max(left, sx*w)
					weight := uint64(wx * wy)
					pr, pg, pb, pa := src.At(b.Min.X+sx, b.Min.Y+sy).RGBA()
					r += uint64(pr) * weight
					g += uint64(pg) * weight
					blue += uint64(pb) * weight
					a += uint64(pa) * weight
				}
			}
			out.Set(x, y, color.RGBA64{
				R: uint16((r + area/2) / area), G: uint16((g + area/2) / area),
				B: uint16((blue + area/2) / area), A: uint16((a + area/2) / area),
			})
		}
	}
	return out
}
