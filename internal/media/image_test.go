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
