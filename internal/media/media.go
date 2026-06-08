// Package media implements the shared image reprocessing pipeline used by both
// the dynamic serving mode (browser uploads) and the static generator.
//
// Every image added to Anatome, in either mode, is processed identically:
//
//	decode -> read capture date + EXIF orientation -> auto-rotate/flip pixels
//	upright -> re-encode every derivative from the decoded, oriented pixels.
//
// All re-encoded outputs carry NO metadata: EXIF, GPS, ICC, XMP and comment
// segments are dropped because the derivatives are written from raw pixels via
// the standard encoders, which emit none of the source metadata. Capture date
// is returned to the caller for sorting/storage but never written into output
// files.
package media

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	_ "image/gif"  // register GIF decoder
	"image/jpeg"
	"image/png"
	"io"
	"os"
	"time"

	"github.com/HugoSmits86/nativewebp"
	xdraw "golang.org/x/image/draw"
	_ "golang.org/x/image/webp" // register WebP decoder
)

// Derivative size names and their longest-edge pixel bounds.
const (
	ThumbLongest   = 480
	DisplayLongest = 1600
	LargeLongest   = 2560
)

// SizeName identifies a display derivative size.
type SizeName string

const (
	Thumb   SizeName = "thumb"
	Display SizeName = "display"
	Large   SizeName = "large"
)

// DisplaySizes lists the WebP display derivatives in ascending order.
var DisplaySizes = []struct {
	Name    SizeName
	Longest int
}{
	{Thumb, ThumbLongest},
	{Display, DisplayLongest},
	{Large, LargeLongest},
}

// SourceInfo describes a decoded, auto-oriented source image ready to produce
// derivatives from.
type SourceInfo struct {
	// Image is the decoded image with EXIF orientation already baked into the
	// pixels (upright).
	Image image.Image
	// Width and Height are the oriented pixel dimensions.
	Width, Height int
	// CaptureDate is the EXIF DateTimeOriginal if present, else the zero time.
	CaptureDate time.Time
	// DownloadFormat is the container the download derivative should use to best
	// match the original: "png" for PNG sources or images with transparency,
	// otherwise "jpg".
	DownloadFormat string
	// HasAlpha reports whether the source image contains transparency.
	HasAlpha bool
}

// DecodeFile reads and processes an image file from disk.
func DecodeFile(path string) (*SourceInfo, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()
	return Decode(f)
}

// Decode reads an image from r, auto-orients it, and reports capture metadata.
// The reader's bytes are consumed.
func Decode(r io.Reader) (*SourceInfo, error) {
	raw, err := io.ReadAll(r)
	if err != nil {
		return nil, fmt.Errorf("read image: %w", err)
	}

	img, format, err := image.Decode(bytes.NewReader(raw))
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}

	// Read EXIF orientation + capture date (JPEG/TIFF-style EXIF only).
	orientation, capture := readEXIF(raw)

	// Bake orientation into pixels.
	img = applyOrientation(img, orientation)

	hasAlpha := imageHasAlpha(img, format)
	downloadFormat := "jpg"
	if format == "png" || hasAlpha {
		downloadFormat = "png"
	}

	b := img.Bounds()
	return &SourceInfo{
		Image:          img,
		Width:          b.Dx(),
		Height:         b.Dy(),
		CaptureDate:    capture,
		DownloadFormat: downloadFormat,
		HasAlpha:       hasAlpha,
	}, nil
}

// ResizeToLongest returns a copy of src scaled so its longest edge is at most
// maxLongest, preserving aspect ratio. Images already within bounds are
// returned re-rendered at full size (still metadata-free).
func ResizeToLongest(src image.Image, maxLongest int) image.Image {
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	nw, nh := w, h
	if w > maxLongest || h > maxLongest {
		if w >= h {
			nw = maxLongest
			nh = h * maxLongest / w
		} else {
			nh = maxLongest
			nw = w * maxLongest / h
		}
	}
	if nw < 1 {
		nw = 1
	}
	if nh < 1 {
		nh = 1
	}
	dst := image.NewRGBA(image.Rect(0, 0, nw, nh))
	xdraw.CatmullRom.Scale(dst, dst.Bounds(), src, b, xdraw.Over, nil)
	return dst
}

// EncodeWebP writes img to w as a lossy-quality WebP with no metadata.
func EncodeWebP(w io.Writer, img image.Image) error {
	if err := nativewebp.Encode(w, img, &nativewebp.Options{}); err != nil {
		return fmt.Errorf("encode webp: %w", err)
	}
	return nil
}

// EncodeDownload writes img to w in the given format ("png" or "jpg"),
// producing a metadata-free file suitable for download/copy.
func EncodeDownload(w io.Writer, img image.Image, format string) error {
	switch format {
	case "png":
		enc := png.Encoder{CompressionLevel: png.DefaultCompression}
		if err := enc.Encode(w, img); err != nil {
			return fmt.Errorf("encode png: %w", err)
		}
	default: // jpg
		// Flatten any alpha onto white so JPEG (no alpha) looks correct.
		if hasAlphaModel(img) {
			img = flattenOnWhite(img)
		}
		if err := jpeg.Encode(w, img, &jpeg.Options{Quality: 90}); err != nil {
			return fmt.Errorf("encode jpeg: %w", err)
		}
	}
	return nil
}

// ---- EXIF parsing (minimal, dependency-free) ----

// readEXIF extracts the Orientation tag and DateTimeOriginal from a JPEG's
// APP1/EXIF segment. Returns orientation 1 (normal) when absent.
func readEXIF(raw []byte) (orientation int, capture time.Time) {
	orientation = 1
	app1 := findEXIFSegment(raw)
	if app1 == nil {
		return orientation, capture
	}
	// app1 starts at "Exif\x00\x00" then TIFF header.
	if len(app1) < 6+8 || string(app1[:4]) != "Exif" {
		return orientation, capture
	}
	tiff := app1[6:]
	if len(tiff) < 8 {
		return orientation, capture
	}
	var bo byteOrder
	switch {
	case tiff[0] == 'I' && tiff[1] == 'I':
		bo = littleEndian
	case tiff[0] == 'M' && tiff[1] == 'M':
		bo = bigEndian
	default:
		return orientation, capture
	}
	ifdOffset := bo.u32(tiff[4:8])
	if int(ifdOffset)+2 > len(tiff) {
		return orientation, capture
	}

	// Walk IFD0 for Orientation (0x0112) and the Exif sub-IFD pointer (0x8769).
	parseIFD(tiff, int(ifdOffset), bo, func(tag uint16, typ uint16, val []byte, valOff int) {
		switch tag {
		case 0x0112: // Orientation (SHORT)
			if len(val) >= 2 {
				o := int(bo.u16(val[:2]))
				if o >= 1 && o <= 8 {
					orientation = o
				}
			}
		case 0x8769: // Exif IFD pointer
			off := int(bo.u32(val[:4]))
			parseIFD(tiff, off, bo, func(t2 uint16, typ2 uint16, v2 []byte, _ int) {
				if t2 == 0x9003 || t2 == 0x0132 { // DateTimeOriginal / DateTime
					if c, ok := parseEXIFTime(v2); ok && capture.IsZero() {
						capture = c
					}
				}
			})
		}
	})
	return orientation, capture
}

// findEXIFSegment locates the APP1 "Exif" payload in a JPEG byte stream.
func findEXIFSegment(raw []byte) []byte {
	if len(raw) < 4 || raw[0] != 0xFF || raw[1] != 0xD8 {
		return nil // not a JPEG
	}
	i := 2
	for i+4 <= len(raw) {
		if raw[i] != 0xFF {
			return nil
		}
		marker := raw[i+1]
		if marker == 0xDA || marker == 0xD9 { // SOS or EOI — no more headers
			return nil
		}
		segLen := int(raw[i+2])<<8 | int(raw[i+3])
		if segLen < 2 || i+2+segLen > len(raw) {
			return nil
		}
		payload := raw[i+4 : i+2+segLen]
		if marker == 0xE1 && len(payload) >= 6 && string(payload[:4]) == "Exif" {
			return payload
		}
		i += 2 + segLen
	}
	return nil
}

type tagFunc func(tag, typ uint16, val []byte, valOff int)

// parseIFD iterates the entries of an IFD at offset within tiff.
func parseIFD(tiff []byte, offset int, bo byteOrder, fn tagFunc) {
	if offset < 0 || offset+2 > len(tiff) {
		return
	}
	count := int(bo.u16(tiff[offset : offset+2]))
	p := offset + 2
	for i := 0; i < count; i++ {
		if p+12 > len(tiff) {
			return
		}
		tag := bo.u16(tiff[p : p+2])
		typ := bo.u16(tiff[p+2 : p+4])
		cnt := bo.u32(tiff[p+4 : p+8])
		valField := tiff[p+8 : p+12]

		size := typeSize(typ) * int(cnt)
		var val []byte
		valOff := p + 8
		if size <= 4 {
			val = valField[:min(size, 4)]
		} else {
			off := int(bo.u32(valField))
			valOff = off
			if off >= 0 && off+size <= len(tiff) {
				val = tiff[off : off+size]
			}
		}
		fn(tag, typ, val, valOff)
		p += 12
	}
}

func parseEXIFTime(v []byte) (time.Time, bool) {
	s := string(bytes.TrimRight(v, "\x00 "))
	// EXIF format: "2006:01:02 15:04:05"
	t, err := time.Parse("2006:01:02 15:04:05", s)
	if err != nil {
		return time.Time{}, false
	}
	return t, true
}

func typeSize(typ uint16) int {
	switch typ {
	case 1, 2, 6, 7: // BYTE, ASCII, SBYTE, UNDEFINED
		return 1
	case 3, 8: // SHORT, SSHORT
		return 2
	case 4, 9, 11: // LONG, SLONG, FLOAT
		return 4
	case 5, 10, 12: // RATIONAL, SRATIONAL, DOUBLE
		return 8
	default:
		return 1
	}
}

type byteOrder int

const (
	littleEndian byteOrder = iota
	bigEndian
)

func (b byteOrder) u16(p []byte) uint16 {
	if len(p) < 2 {
		return 0
	}
	if b == littleEndian {
		return uint16(p[0]) | uint16(p[1])<<8
	}
	return uint16(p[1]) | uint16(p[0])<<8
}

func (b byteOrder) u32(p []byte) uint32 {
	if len(p) < 4 {
		return 0
	}
	if b == littleEndian {
		return uint32(p[0]) | uint32(p[1])<<8 | uint32(p[2])<<16 | uint32(p[3])<<24
	}
	return uint32(p[3]) | uint32(p[2])<<8 | uint32(p[1])<<16 | uint32(p[0])<<24
}

// ---- Orientation transforms ----

// applyOrientation returns img with the given EXIF orientation baked into the
// pixels so the result is upright. Orientation values follow the EXIF spec
// (1=normal ... 8=rotate 270 CW).
func applyOrientation(img image.Image, orientation int) image.Image {
	switch orientation {
	case 1:
		return img
	case 2:
		return flipH(img)
	case 3:
		return rotate180(img)
	case 4:
		return flipV(img)
	case 5:
		return flipH(rotate90(img))
	case 6:
		return rotate90(img)
	case 7:
		return flipH(rotate270(img))
	case 8:
		return rotate270(img)
	default:
		return img
	}
}

func toRGBA(img image.Image) *image.RGBA {
	if r, ok := img.(*image.RGBA); ok {
		return r
	}
	b := img.Bounds()
	dst := image.NewRGBA(image.Rect(0, 0, b.Dx(), b.Dy()))
	draw.Draw(dst, dst.Bounds(), img, b.Min, draw.Src)
	return dst
}

func rotate90(img image.Image) image.Image {
	src := toRGBA(img)
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(h-1-y, x, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate180(img image.Image) image.Image {
	src := toRGBA(img)
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, h-1-y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func rotate270(img image.Image) image.Image {
	src := toRGBA(img)
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, h, w))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(y, w-1-x, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func flipH(img image.Image) image.Image {
	src := toRGBA(img)
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(w-1-x, y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

func flipV(img image.Image) image.Image {
	src := toRGBA(img)
	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	for y := 0; y < h; y++ {
		for x := 0; x < w; x++ {
			dst.Set(x, h-1-y, src.At(b.Min.X+x, b.Min.Y+y))
		}
	}
	return dst
}

// ---- Alpha helpers ----

func imageHasAlpha(img image.Image, format string) bool {
	if format == "jpeg" || format == "jpg" {
		return false
	}
	return hasAlphaModel(img)
}

func hasAlphaModel(img image.Image) bool {
	switch img.(type) {
	case *image.NRGBA, *image.RGBA, *image.NRGBA64, *image.RGBA64, *image.Paletted:
		// These can carry alpha; sample to confirm any non-opaque pixel.
		b := img.Bounds()
		stepX := max(1, b.Dx()/64)
		stepY := max(1, b.Dy()/64)
		for y := b.Min.Y; y < b.Max.Y; y += stepY {
			for x := b.Min.X; x < b.Max.X; x += stepX {
				if _, _, _, a := img.At(x, y).RGBA(); a < 0xffff {
					return true
				}
			}
		}
	}
	return false
}

func flattenOnWhite(img image.Image) image.Image {
	b := img.Bounds()
	dst := image.NewRGBA(b)
	draw.Draw(dst, b, image.NewUniform(image.White), image.Point{}, draw.Src)
	draw.Draw(dst, b, img, b.Min, draw.Over)
	return dst
}
