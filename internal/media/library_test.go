package media_test

import (
	"bytes"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/media"
)

func picture(t *testing.T, background color.Color) *fstest.MapFile {
	t.Helper()
	canvas := image.NewRGBA(image.Rect(0, 0, 30, 20))
	draw.Draw(canvas, canvas.Bounds(), image.NewUniform(background), image.Point{}, draw.Src)
	var data bytes.Buffer
	if err := png.Encode(&data, canvas); err != nil {
		t.Fatal(err)
	}
	return &fstest.MapFile{Data: data.Bytes()}
}

func TestRasterFigures(t *testing.T) {
	library := media.NewLibrary(&media.LibraryDeps{Files: fstest.MapFS{
		"ema/plot.png":  picture(t, color.White),
		"ema/photo.png": picture(t, color.Gray{Y: 80}),
	}})

	t.Run("a plot on white paper is recognised with its size", func(t *testing.T) {
		figure, err := library.Figure("/media/ema/plot.png")
		if err != nil {
			t.Fatal(err)
		}
		if figure.Width != 30 || figure.Height != 20 || !figure.OnPaper {
			t.Errorf("got %+v", figure)
		}
	})
	t.Run("a photograph is not paper", func(t *testing.T) {
		figure, err := library.Figure("/media/ema/photo.png")
		if err != nil || figure.OnPaper {
			t.Errorf("got %+v, %v", figure, err)
		}
	})
}

func TestAnimatedWebP(t *testing.T) {
	header := []byte("RIFF\x16\x00\x00\x00WEBPVP8X\x0a\x00\x00\x00\x02\x00\x00\x00\x2b\x01\x00\xc7\x00\x00")
	still := bytes.Clone(header)
	still[20] = 0
	library := media.NewLibrary(&media.LibraryDeps{Files: fstest.MapFS{
		"sweep.webp": {Data: header},
		"still.webp": {Data: still},
		"cut.webp":   {Data: header[:29]},
	}})

	t.Run("an animation has the size of its canvas", func(t *testing.T) {
		figure, err := library.Figure("/media/sweep.webp")
		if err != nil {
			t.Fatal(err)
		}
		if figure != (media.Figure{Kind: media.Raster, Width: 300, Height: 200}) {
			t.Errorf("got %+v", figure)
		}
	})
	t.Run("a still or truncated file is an error", func(t *testing.T) {
		for _, name := range []string{"still.webp", "cut.webp"} {
			if _, err := library.Figure("/media/" + name); err == nil {
				t.Errorf("%s was accepted", name)
			}
		}
	})
}

func TestDrawingsKeepOnlyTheirMarkup(t *testing.T) {
	library := media.NewLibrary(&media.LibraryDeps{Files: fstest.MapFS{
		"a.svg": {Data: []byte("<?xml version=\"1.0\"?>\n<svg viewBox=\"0 0 1 1\"></svg>\n")},
	}})
	figure, err := library.Figure("/media/a.svg")
	if err != nil {
		t.Fatal(err)
	}
	if figure.Kind != media.Drawing || figure.Markup != `<svg viewBox="0 0 1 1"></svg>` {
		t.Errorf("got %+v", figure)
	}
}

func TestDrawingsWithInlineStylesAreErrors(t *testing.T) {
	library := media.NewLibrary(&media.LibraryDeps{Files: fstest.MapFS{
		"attribute.svg": {Data: []byte(`<svg><path style="fill: none"/></svg>`)},
		"element.svg":   {Data: []byte(`<svg><style>path { fill: none }</style></svg>`)},
	}})
	if _, err := library.Figure("/media/attribute.svg"); err == nil {
		t.Error("a style attribute was accepted")
	}
	if _, err := library.Figure("/media/element.svg"); err == nil {
		t.Error("a <style> element was accepted")
	}
}

func TestMissingAndForeignImagesAreErrors(t *testing.T) {
	library := media.NewLibrary(&media.LibraryDeps{Files: fstest.MapFS{}})
	if _, err := library.Figure("/media/gone.png"); err == nil {
		t.Error("a missing image was accepted")
	}
	if _, err := library.Figure("https://example.com/a.png"); err == nil {
		t.Error("a third-party image was accepted")
	}
}
