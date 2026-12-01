package media

import (
	"bytes"
	"encoding/binary"
	"errors"
	"hash/crc32"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"
)

func imageFixture(t *testing.T, kind string) []byte {
	t.Helper()
	p := image.NewNRGBA(image.Rect(0, 0, 4, 3))
	p.SetNRGBA(1, 1, color.NRGBA{R: 200, G: 120, B: 30, A: 80})
	var b bytes.Buffer
	var err error
	if kind == "jpeg" {
		err = jpeg.Encode(&b, p, nil)
	} else {
		err = png.Encode(&b, p)
	}
	if err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}

func TestNormalizeRaster(t *testing.T) {
	for _, kind := range []string{"png", "jpeg"} {
		data := imageFixture(t, kind)
		if kind == "jpeg" {
			// A legal JPEG comment segment immediately after SOI.
			comment := []byte("private-metadata")
			segment := []byte{0xff, 0xfe, 0, byte(len(comment) + 2)}
			data = append(append(append([]byte{}, data[:2]...), segment...), append(comment, data[2:]...)...)
		}
		data = append(data, []byte("private-trailing-payload")...)
		r, err := NormalizeRaster(data)
		if err != nil || r.MIME != "image/"+kind || r.Width != 4 || r.Height != 3 {
			t.Fatal(r.MIME, r.Width, r.Height, err)
		}
		if bytes.Contains(r.Bytes, []byte("private-metadata")) || bytes.Contains(r.Bytes, []byte("private-trailing-payload")) {
			t.Fatal("original container metadata survived")
		}
		img, actual, err := image.Decode(bytes.NewReader(r.Bytes))
		if err != nil || actual != kind || img.Bounds() != image.Rect(0, 0, 4, 3) {
			t.Fatal("normalized image invalid", err)
		}
		if kind == "png" && color.NRGBAModel.Convert(img.At(1, 1)).(color.NRGBA).A != 80 {
			t.Fatal("PNG transparency changed")
		}
	}
}

func TestRejectRaster(t *testing.T) {
	valid := imageFixture(t, "png")
	huge := bytes.Clone(valid)
	// Modify IHDR dimensions and CRC without allocating a giant bitmap.
	binary.BigEndian.PutUint32(huge[16:20], uint32(MaxDimension+1))
	binary.BigEndian.PutUint32(huge[29:33], crc32.ChecksumIEEE(huge[12:29]))
	if _, _, err := image.DecodeConfig(bytes.NewReader(huge)); err != nil {
		t.Fatal("invalid oversized config fixture", err)
	}
	for _, data := range [][]byte{
		nil, []byte("<svg xmlns='http://www.w3.org/2000/svg'/>"),
		[]byte("<html><script>alert(1)</script></html>"), []byte("GIF89a"),
		valid[:len(valid)/2], huge, make([]byte, MaxImageBytes+1),
	} {
		if _, err := NormalizeRaster(data); !errors.Is(err, ErrInvalidImage) {
			t.Fatal("invalid input accepted", len(data), err)
		}
	}
	if allowedDimensions(4096, 4096) || allowedDimensions(0, 1) || !allowedDimensions(2048, 4096) {
		t.Fatal("pixel bound")
	}
	var b limitedBuffer
	if _, err := b.Write(make([]byte, MaxImageBytes)); err != nil {
		t.Fatal(err)
	}
	if _, err := b.Write([]byte{1}); !errors.Is(err, ErrInvalidImage) {
		t.Fatal("encoded output bound", err)
	}
}

func TestRasterCompressionProfiles(t *testing.T) {
	// Deterministic high-detail photographic proxy, not a real photo corpus.
	img := image.NewNRGBA(image.Rect(0, 0, 2304, 1152))
	for y := 0; y < 1152; y++ {
		for x := 0; x < 2304; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: uint8(x/9 + y%19), G: uint8(y/5 + x%31), B: uint8((x+y)/12 + (x*y)%37), A: 255})
		}
	}
	var raw bytes.Buffer
	if err := jpeg.Encode(&raw, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		side   int
		height int
	}{{PortraitSide, 512}, {AttachmentSide, 1024}} {
		r, err := NormalizeRasterFor(raw.Bytes(), tc.side)
		if err != nil || r.Width != tc.side || r.Height != tc.height || r.MIME != "image/jpeg" {
			t.Fatal("wrong compression profile", r.Width, r.Height, err)
		}
		if len(r.Bytes) >= raw.Len() {
			t.Fatal("fixture did not compress", raw.Len(), len(r.Bytes))
		}
		t.Logf("synthetic JPEG %d -> %d bytes, %dx%d", raw.Len(), len(r.Bytes), r.Width, r.Height)
	}
	if w, h := fittedSize(1, 4096, PortraitSide); w != 1 || h != 1024 {
		t.Fatal("extreme aspect ratio", w, h)
	}
	if w, h := fittedSize(9, 7, PortraitSide); w != 9 || h != 7 {
		t.Fatal("upscaled small image", w, h)
	}
}

func TestAreaFitPreservesAlpha(t *testing.T) {
	img := image.NewNRGBA(image.Rect(4, 8, 6, 9))
	img.SetNRGBA(4, 8, color.NRGBA{R: 255, A: 255})
	img.SetNRGBA(5, 8, color.NRGBA{B: 255, A: 0})
	out := fitRaster(img, 1)
	p := out.NRGBAAt(0, 0)
	if p.R < 254 || p.G != 0 || p.B != 0 || p.A < 127 || p.A > 128 {
		t.Fatal("incorrect premultiplied area reduction", p)
	}
	img = image.NewNRGBA(image.Rect(0, 0, 1026, 513))
	for y := 0; y < 513; y++ {
		for x := 0; x < 1026; x++ {
			img.SetNRGBA(x, y, color.NRGBA{R: 180, G: 90, B: 30, A: 128})
		}
	}
	var raw bytes.Buffer
	if err := png.Encode(&raw, img); err != nil {
		t.Fatal(err)
	}
	r, err := NormalizeRasterFor(raw.Bytes(), PortraitSide)
	if err != nil || r.MIME != "image/png" || r.Width != 1024 || r.Height != 512 {
		t.Fatal("PNG profile", err)
	}
	decoded, err := png.Decode(bytes.NewReader(r.Bytes))
	if err != nil {
		t.Fatal(err)
	}
	if p := color.NRGBAModel.Convert(decoded.At(0, 0)).(color.NRGBA); p.A != 128 || p.R < 178 || p.R > 181 {
		t.Fatal("PNG alpha/color lost", p)
	}
}
