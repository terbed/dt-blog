package pagination

import "slices"

type Strip interface {
	Height() float64
}

type Section[S Strip] struct {
	// Above and Between are space: a page never starts with them.
	Above     []S
	Heading   []S
	Continued []S
	Between   []S
	Blocks    [][]S
}

// Paginate turns the page before a block that does not fit, and repeats the
// heading. Only a block taller than a whole page is ever split.
func Paginate[S Strip](height float64, sections []Section[S]) [][]S {
	book := book[S]{height: height, pages: [][]S{nil}}
	for _, section := range sections {
		lead, top := slices.Concat(section.Above, section.Heading), section.Heading
		for _, block := range section.Blocks {
			switch {
			case book.blank():
				book.add(top)
			case book.fits(slices.Concat(lead, block)):
				book.add(lead)
			default:
				book.turn(top)
			}
			for index := range block {
				strip := block[index : index+1]
				if !book.fits(strip) {
					book.turn(section.Continued)
				}
				book.add(strip)
			}
			lead, top = section.Between, section.Continued
		}
	}
	return book.pages
}

type book[S Strip] struct {
	height float64
	filled float64
	pages  [][]S
}

func (b *book[S]) blank() bool { return len(b.pages[len(b.pages)-1]) == 0 }

func (b *book[S]) fits(strips []S) bool { return b.filled+total(strips) <= b.height }

func (b *book[S]) add(strips []S) {
	last := len(b.pages) - 1
	b.pages[last] = append(b.pages[last], strips...)
	b.filled += total(strips)
}

func (b *book[S]) turn(top []S) {
	b.pages, b.filled = append(b.pages, nil), 0
	b.add(top)
}

func total[S Strip](strips []S) float64 {
	height := 0.0
	for _, strip := range strips {
		height += strip.Height()
	}
	return height
}
