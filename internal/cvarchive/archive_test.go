package cvarchive_test

import (
	"bytes"
	"compress/zlib"
	"errors"
	"fmt"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/cvarchive"
)

type printer struct {
	layout      string
	compression int
}

func (p printer) PDF(resume cv.CV) ([]byte, error) {
	var stream bytes.Buffer
	writer, err := zlib.NewWriterLevel(&stream, p.compression)
	if err != nil {
		return nil, err
	}
	if _, err := fmt.Fprintf(writer, "%s %s %s", p.layout, resume.Name, bytes.Repeat([]byte("page "), 200)); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return fmt.Appendf(nil, "%%PDF\n<</Length %d>>\nstream\n%s\nendstream\nxref\n%d\n", stream.Len(), stream.Bytes(), stream.Len()), nil
}

type shelf struct{ fstest.MapFS }

func (s shelf) Write(name string, data []byte) error {
	s.MapFS[name] = &fstest.MapFile{Data: data}
	return nil
}

func archive(shelf shelf, printer printer) *cvarchive.Archive {
	return cvarchive.New(&cvarchive.Deps{Files: shelf, Output: shelf, Renderer: printer})
}

func printed(t *testing.T, printer printer) shelf {
	t.Helper()
	shelf := shelf{fstest.MapFS{}}
	if err := archive(shelf, printer).Refresh(cv.CV{Name: "Dániel"}); err != nil {
		t.Fatal(err)
	}
	return shelf
}

func TestACurrentPDFIsServed(t *testing.T) {
	shelf := printed(t, printer{layout: "graph", compression: 6})
	t.Run("as it was printed", func(t *testing.T) {
		if _, err := archive(shelf, printer{layout: "graph", compression: 6}).PDF(cv.CV{Name: "Dániel"}); err != nil {
			t.Error(err)
		}
	})
	t.Run("even when this machine compresses differently", func(t *testing.T) {
		if _, err := archive(shelf, printer{layout: "graph", compression: 1}).PDF(cv.CV{Name: "Dániel"}); err != nil {
			t.Error(err)
		}
	})
}

func TestAStalePDFIsRefused(t *testing.T) {
	current := printer{layout: "graph", compression: 6}
	t.Run("when the CV changed", func(t *testing.T) {
		if _, err := archive(printed(t, current), current).PDF(cv.CV{Name: "Daniel"}); !errors.Is(err, cvarchive.ErrStale) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("when only the layout changed", func(t *testing.T) {
		changed := printer{layout: "other graph", compression: 6}
		if _, err := archive(printed(t, current), changed).PDF(cv.CV{Name: "Dániel"}); !errors.Is(err, cvarchive.ErrStale) {
			t.Errorf("got %v", err)
		}
	})
	t.Run("when it was never printed", func(t *testing.T) {
		if _, err := archive(shelf{fstest.MapFS{}}, current).PDF(cv.CV{}); !errors.Is(err, cvarchive.ErrStale) {
			t.Errorf("got %v", err)
		}
	})
}
