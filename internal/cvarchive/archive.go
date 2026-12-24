package cvarchive

import (
	"errors"
	"io/fs"
	"strings"

	"terbe.dev/site/internal/cv"
)

var pdfFile = strings.TrimPrefix(cv.PDFPath, "/")

var ErrStale = errors.New("static" + cv.PDFPath + " is not what the CV renders to now; run: just cv")

type Renderer interface {
	PDF(resume cv.CV) ([]byte, error)
}

type Output interface {
	Write(name string, data []byte) error
}

type Deps struct {
	Files    fs.FS
	Output   Output
	Renderer Renderer
}

type Archive struct {
	files    fs.FS
	output   Output
	renderer Renderer
}

func New(deps *Deps) *Archive {
	return &Archive{files: deps.Files, output: deps.Output, renderer: deps.Renderer}
}

func (a *Archive) PDF(resume cv.CV) ([]byte, error) {
	tracked, err := fs.ReadFile(a.files, pdfFile)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, ErrStale
	}
	if err != nil {
		return nil, err
	}
	fresh, err := a.renderer.PDF(resume)
	if err != nil {
		return nil, err
	}
	if !samePages(tracked, fresh) {
		return nil, ErrStale
	}
	return tracked, nil
}

func (a *Archive) Refresh(resume cv.CV) error {
	pdf, err := a.renderer.PDF(resume)
	if err != nil {
		return err
	}
	return a.output.Write(pdfFile, pdf)
}
