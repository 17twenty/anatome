package media_test

import (
	"bytes"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"testing"

	"github.com/17twenty/anatome/internal/media"
	"golang.org/x/image/webp"
)

// makeJPEGWithEXIFOrientation builds a small JPEG and injects an APP1/EXIF
// segment declaring the given orientation. The base image is a 4x2 image with a
// distinctive top-left red pixel so we can verify rotation.
func makeJPEGWithEXIFOrientation(t *testing.T, orientation byte) []byte {
	t.Helper()
	// 4 wide x 2 tall: mark top-left red, rest blue.
	img := image.NewRGBA(image.Rect(0, 0, 4, 2))
	for y := 0; y < 2; y++ {
		for x := 0; x < 4; x++ {
			img.Set(x, y, color.RGBA{0, 0, 255, 255})
		}
	}
	img.Set(0, 0, color.RGBA{255, 0, 0, 255})

	var base bytes.Buffer
	if err := jpeg.Encode(&base, img, &jpeg.Options{Quality: 95}); err != nil {
		t.Fatalf("encode base jpeg: %v", err)
	}
	return injectEXIFOrientation(base.Bytes(), orientation)
}

// injectEXIFOrientation inserts an APP1 EXIF segment with an Orientation tag
// right after the SOI marker. Big-endian TIFF.
func injectEXIFOrientation(jpegBytes []byte, orientation byte) []byte {
	// TIFF header (big endian) + IFD0 with 1 entry: Orientation (0x0112, SHORT).
	tiff := []byte{
		'M', 'M', 0x00, 0x2A, // big endian, magic 42
		0x00, 0x00, 0x00, 0x08, // IFD0 offset = 8
		0x00, 0x01, // entry count = 1
		0x01, 0x12, // tag = Orientation
		0x00, 0x03, // type = SHORT
		0x00, 0x00, 0x00, 0x01, // count = 1
		0x00, orientation, 0x00, 0x00, // value (SHORT in first 2 bytes)
		0x00, 0x00, 0x00, 0x00, // next IFD = 0
	}
	exif := append([]byte("Exif\x00\x00"), tiff...)
	segLen := len(exif) + 2
	app1 := []byte{0xFF, 0xE1, byte(segLen >> 8), byte(segLen & 0xff)}
	app1 = append(app1, exif...)

	out := make([]byte, 0, len(jpegBytes)+len(app1))
	out = append(out, jpegBytes[:2]...) // SOI
	out = append(out, app1...)
	out = append(out, jpegBytes[2:]...)
	return out
}

func TestDecodeAppliesOrientationAndDropsMetadata(t *testing.T) {
	// Orientation 6 = rotate 90 CW: a 4x2 image becomes 2x4.
	src := makeJPEGWithEXIFOrientation(t, 6)
	info, err := media.Decode(bytes.NewReader(src))
	if err != nil {
		t.Fatalf("Decode: %v", err)
	}
	if info.Width != 2 || info.Height != 4 {
		t.Errorf("oriented dims = %dx%d, want 2x4", info.Width, info.Height)
	}

	// Encode a WebP display derivative and confirm it decodes and has no EXIF.
	var buf bytes.Buffer
	if err := media.EncodeWebP(&buf, info.Image); err != nil {
		t.Fatalf("EncodeWebP: %v", err)
	}
	if bytes.Contains(buf.Bytes(), []byte("Exif")) {
		t.Error("WebP derivative contains EXIF metadata")
	}
	if _, err := webp.Decode(bytes.NewReader(buf.Bytes())); err != nil {
		t.Errorf("WebP derivative does not decode: %v", err)
	}
}

func TestDownloadFormatMatchesOriginal(t *testing.T) {
	// JPEG source -> jpg download format.
	jpegSrc := makeJPEGWithEXIFOrientation(t, 1)
	info, err := media.Decode(bytes.NewReader(jpegSrc))
	if err != nil {
		t.Fatalf("decode jpeg: %v", err)
	}
	if info.DownloadFormat != "jpg" {
		t.Errorf("jpeg source download format = %q, want jpg", info.DownloadFormat)
	}

	// PNG with transparency -> png download format.
	pimg := image.NewNRGBA(image.Rect(0, 0, 8, 8))
	pimg.Set(0, 0, color.NRGBA{255, 0, 0, 128}) // semi-transparent
	var pbuf bytes.Buffer
	if err := png.Encode(&pbuf, pimg); err != nil {
		t.Fatalf("encode png: %v", err)
	}
	pinfo, err := media.Decode(bytes.NewReader(pbuf.Bytes()))
	if err != nil {
		t.Fatalf("decode png: %v", err)
	}
	if pinfo.DownloadFormat != "png" {
		t.Errorf("png source download format = %q, want png", pinfo.DownloadFormat)
	}
	if !pinfo.HasAlpha {
		t.Error("expected transparent png to report HasAlpha=true")
	}
}

func TestEncodeDownloadProducesValidImages(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 16, 16))
	for y := 0; y < 16; y++ {
		for x := 0; x < 16; x++ {
			img.Set(x, y, color.RGBA{uint8(x * 16), uint8(y * 16), 100, 255})
		}
	}

	var jbuf bytes.Buffer
	if err := media.EncodeDownload(&jbuf, img, "jpg"); err != nil {
		t.Fatalf("EncodeDownload jpg: %v", err)
	}
	if _, err := jpeg.Decode(bytes.NewReader(jbuf.Bytes())); err != nil {
		t.Errorf("jpg download invalid: %v", err)
	}

	var pbuf bytes.Buffer
	if err := media.EncodeDownload(&pbuf, img, "png"); err != nil {
		t.Fatalf("EncodeDownload png: %v", err)
	}
	if _, err := png.Decode(bytes.NewReader(pbuf.Bytes())); err != nil {
		t.Errorf("png download invalid: %v", err)
	}
}

func TestResizeToLongest(t *testing.T) {
	img := image.NewRGBA(image.Rect(0, 0, 1000, 500))
	out := media.ResizeToLongest(img, 480)
	b := out.Bounds()
	if b.Dx() != 480 || b.Dy() != 240 {
		t.Errorf("resized to %dx%d, want 480x240", b.Dx(), b.Dy())
	}
	// Smaller-than-bound images are re-rendered at original size.
	small := image.NewRGBA(image.Rect(0, 0, 100, 80))
	out2 := media.ResizeToLongest(small, 480)
	if out2.Bounds().Dx() != 100 || out2.Bounds().Dy() != 80 {
		t.Errorf("small resize changed dims to %v", out2.Bounds())
	}
}
