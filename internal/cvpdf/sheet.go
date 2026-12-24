package cvpdf

import (
	"strings"
	"unicode/utf8"

	"codeberg.org/go-pdf/fpdf"
)

const (
	family      = "Plex"
	regularFont = "fonts/IBMPlexMono-Regular.ttf"
	boldFont    = "fonts/IBMPlexMono-SemiBold.ttf"

	fontSize   = 8.6
	cell       = fontSize * 0.6
	leading    = 11.0
	pageWidth  = 595.28
	pageHeight = 841.89
	marginX    = (pageWidth - columns*cell) / 2
	marginY    = 38.0

	ink   = 0x1b
	muted = 0x64
	rule  = 0x8c
	guide = 0xb4
	paper = 0xff
)

type run struct {
	text    string
	bold    bool
	dim     bool
	inverse bool
	url     string
}

func (r run) width() int { return utf8.RuneCountInString(r.text) }

type sheet struct {
	pdf  *fpdf.Fpdf
	line float64
}

func newSheet(pdf *fpdf.Fpdf) (*sheet, error) {
	regular, err := fonts.ReadFile(regularFont)
	if err != nil {
		return nil, err
	}
	bold, err := fonts.ReadFile(boldFont)
	if err != nil {
		return nil, err
	}
	pdf.AddUTF8FontFromBytes(family, "", regular)
	pdf.AddUTF8FontFromBytes(family, "B", bold)
	pdf.SetAutoPageBreak(false, 0)
	return &sheet{pdf: pdf}, pdf.Error()
}

func (s *sheet) x(column int) float64 { return marginX + float64(column)*cell }
func (s *sheet) top() float64         { return marginY + s.line*leading }

func (s *sheet) page(page block) {
	s.pdf.AddPage()
	s.line = 0
	for _, strip := range page {
		s.strip(strip)
		s.line += strip.lines
	}
}

func (s *sheet) strip(strip strip) {
	if strip.bar {
		s.bar()
	}
	s.rail(strip)
	for _, text := range strip.texts {
		s.text(text.column, text.runs...)
	}
}

func (s *sheet) text(column int, runs ...run) {
	baseline := s.top() + leading*0.72
	for _, run := range runs {
		style, shade := "", ink
		if run.bold {
			style = "B"
		}
		if run.dim {
			shade = muted
		}
		if run.inverse {
			shade = paper
		}
		s.pdf.SetFont(family, style, fontSize)
		s.pdf.SetTextColor(shade, shade, shade)
		s.pdf.Text(s.x(column), baseline, run.text)
		if run.url != "" {
			width := float64(run.width()) * cell
			s.stroke(rule, 0.4)
			s.pdf.Line(s.x(column), baseline+2.2, s.x(column)+width, baseline+2.2)
			s.pdf.LinkString(s.x(column), s.top(), width, leading, run.url)
		}
		column += run.width()
	}
}

func (s *sheet) bar() {
	s.pdf.SetFillColor(ink, ink, ink)
	s.pdf.Rect(s.x(-1), s.top(), (columns+2)*cell, leading, "F")
}

func (s *sheet) rail(strip strip) {
	const (
		dotRadius = 2.3
		dash      = 2.4
		period    = leading / 2
	)
	x, middle := s.x(0)+cell/2, s.top()+strip.lines*leading/2
	from, to := middle, middle
	if strip.rail.above {
		from = s.top()
	}
	if strip.rail.below {
		to = s.top() + strip.lines*leading
	}
	if from < to {
		s.stroke(guide, 0.9)
		s.pdf.SetDashPattern([]float64{dash, period - dash}, dash/2)
		s.pdf.Line(x, from, x, to)
		s.pdf.SetDashPattern(nil, 0)
	}
	if strip.rail.dot {
		s.pdf.SetFillColor(ink, ink, ink)
		s.pdf.Circle(x, middle, dotRadius, "F")
	}
}

func (s *sheet) stroke(shade int, width float64) {
	s.pdf.SetDrawColor(shade, shade, shade)
	s.pdf.SetLineWidth(width)
}

func wrap(runs []run, columns int) [][]run {
	var lines [][]run
	var line []run
	used := 0
	for _, styled := range runs {
		for index, word := range strings.SplitAfter(styled.text, " ") {
			visible := utf8.RuneCountInString(strings.TrimRight(word, " "))
			if visible > 0 && used > 0 && used+visible > columns {
				lines, line, used = append(lines, line), nil, 0
			}
			piece := styled
			piece.text = word
			last := len(line) - 1
			if index > 0 && last >= 0 {
				line[last].text += word
			} else {
				line = append(line, piece)
			}
			used += utf8.RuneCountInString(word)
		}
	}
	return append(lines, line)
}
