package media

import (
	"bytes"
	"errors"
	"fmt"
	"image"
	"image/color"
	_ "image/gif"
	_ "image/jpeg"
	_ "image/png"
	"io/fs"
	"path"
	"regexp"
	"strings"
)

var inlineStyle = regexp.MustCompile(`(?i)<style|\sstyle\s*=`)

type Kind int

const (
	Raster Kind = iota
	Drawing
)

type Figure struct {
	Kind    Kind
	Width   int
	Height  int
	OnPaper bool
	Markup  string
}

type LibraryDeps struct {
	Files fs.FS
}

type Library struct {
	files   fs.FS
	figures map[string]Figure
}

func NewLibrary(deps *LibraryDeps) *Library {
	return &Library{files: deps.Files, figures: map[string]Figure{}}
}

func (l *Library) Figure(url string) (Figure, error) {
	if figure, known := l.figures[url]; known {
		return figure, nil
	}
	figure, err := l.load(url)
	if err == nil {
		l.figures[url] = figure
	}
	return figure, err
}

func (l *Library) load(url string) (Figure, error) {
	name, inside := strings.CutPrefix(url, "/media/")
	if !inside {
		return Figure{}, fmt.Errorf("image %s is not under /media/", url)
	}
	data, err := fs.ReadFile(l.files, name)
	if errors.Is(err, fs.ErrNotExist) {
		return Figure{}, fmt.Errorf("image %s does not exist", url)
	}
	if err != nil {
		return Figure{}, err
	}
	if path.Ext(name) == ".svg" {
		return drawing(url, data)
	}
	if path.Ext(name) == ".webp" {
		return animation(url, data)
	}
	decoded, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return Figure{}, fmt.Errorf("image %s: %w", url, err)
	}
	size := decoded.Bounds()
	return Figure{Kind: Raster, Width: size.Dx(), Height: size.Dy(), OnPaper: onPaper(decoded)}, nil
}

func drawing(url string, data []byte) (Figure, error) {
	start := bytes.Index(data, []byte("<svg"))
	if start < 0 {
		return Figure{}, fmt.Errorf("image %s has no <svg> element", url)
	}
	if inlineStyle.Match(data[start:]) {
		return Figure{}, fmt.Errorf("image %s has a <style> element or a style attribute, which the Content-Security-Policy blocks; use attributes such as fill", url)
	}
	return Figure{Kind: Drawing, Markup: strings.TrimSpace(string(data[start:]))}, nil
}

// animation reads the canvas size from the VP8X header, as the standard library has no WebP decoder.
func animation(url string, data []byte) (Figure, error) {
	const (
		headerSize   = 30
		animatedFlag = 0x02
	)
	if len(data) < headerSize || string(data[:4]) != "RIFF" || string(data[8:16]) != "WEBPVP8X" || data[20]&animatedFlag == 0 {
		return Figure{}, fmt.Errorf("image %s is not an animated WebP; use PNG or JPEG for still images", url)
	}
	return Figure{Kind: Raster, Width: 1 + uint24(data[24:27]), Height: 1 + uint24(data[27:30])}, nil
}

func uint24(data []byte) int {
	return int(data[0]) | int(data[1])<<8 | int(data[2])<<16
}

// onPaper recognises plots: all four corners are white or transparent.
func onPaper(picture image.Image) bool {
	area := picture.Bounds()
	right, bottom := area.Max.X-1, area.Max.Y-1
	return blank(picture.At(area.Min.X, area.Min.Y)) && blank(picture.At(right, area.Min.Y)) &&
		blank(picture.At(area.Min.X, bottom)) && blank(picture.At(right, bottom))
}

func blank(pixel color.Color) bool {
	const nearlyWhite = 0xf000
	red, green, blue, alpha := pixel.RGBA()
	return alpha == 0 || (red > nearlyWhite && green > nearlyWhite && blue > nearlyWhite)
}
