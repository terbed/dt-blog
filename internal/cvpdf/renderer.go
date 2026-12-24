package cvpdf

import (
	"bytes"
	"embed"
	"time"

	"codeberg.org/go-pdf/fpdf"

	"terbe.dev/site/internal/cv"
)

//go:embed fonts/*.ttf
var fonts embed.FS

type Renderer struct{}

func NewRenderer() *Renderer { return &Renderer{} }

func (r *Renderer) PDF(resume cv.CV) ([]byte, error) {
	document := fpdf.New("P", "pt", "A4", "")
	epoch := time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)
	document.SetCreationDate(epoch)
	document.SetModificationDate(epoch)
	document.SetCatalogSort(true)
	document.SetTitle(resume.Name+" – curriculum vitae", true)
	document.SetAuthor(resume.Name, true)
	document.SetSubject(resume.Headline, true)
	document.SetLang("en")

	sheet, err := newSheet(document)
	if err != nil {
		return nil, err
	}
	for _, page := range layout(resume) {
		sheet.page(page)
	}
	var out bytes.Buffer
	if err := document.Output(&out); err != nil {
		return nil, err
	}
	return out.Bytes(), nil
}
