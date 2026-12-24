package cvpdf

import (
	"strings"

	"terbe.dev/site/internal/cv"
	"terbe.dev/site/internal/pagination"
	"terbe.dev/site/internal/timeline"
)

const (
	columns   = 96
	pageLines = (pageHeight - 2*marginY) / leading
)

// strip is the full width of a page and a line of text high, or part of one.
type strip struct {
	lines float64
	bar   bool
	rail  rail
	texts []text
}

// rail is the piece of the timeline that a strip carries. Its dashes meet from
// strip to strip as long as each is a whole number of half lines high.
type rail struct {
	above, dot, below bool
}

func (s strip) Height() float64 { return s.lines }

type text struct {
	column int
	runs   []run
}

type (
	section = pagination.Section[strip]
	block   = []strip
)

func layout(resume cv.CV) []block {
	return pagination.Paginate(pageLines, []section{
		header(resume),
		history("Experience", timeline.Experience(resume.Experience)),
		history("Education", timeline.Education(resume.Education)),
		skills(resume.Skills),
		publications(resume.Publications),
		conferences(resume.Talks),
	})
}

func titled(title string) section {
	name := run{text: title, bold: true}
	heading := func(runs ...run) block { return block{{lines: 1.5, texts: []text{{runs: runs}}}} }
	return section{
		Above: block{{lines: 1.5}}, Heading: heading(name), Continued: heading(name, run{text: " (continued)", dim: true}),
	}
}

func header(resume cv.CV) section {
	headline := run{text: resume.Headline}
	contacts := []run{{text: resume.Email, url: "mailto:" + resume.Email}}
	for _, link := range resume.Links {
		contacts = append(contacts, run{text: "  "}, run{text: link.Label, url: link.URL})
	}
	column := headline.width() + 4
	strips := lines(column, wrap(contacts, columns-column))
	strips[0].texts = append(strips[0].texts, text{runs: []run{headline}})
	name := strip{bar: true, lines: 1.5, texts: []text{{runs: []run{{text: resume.Name, bold: true, inverse: true}}}}}
	return section{Blocks: []block{append(block{name}, strips...)}}
}

func history(title string, entries []timeline.Entry) section {
	section := titled(title)
	for index, entry := range entries {
		strips := position(entry)
		first, last := index == 0, index == len(entries)-1
		strips[0].rail = rail{above: !first, dot: true, below: !last}
		if !last {
			strips = append(strips, strip{lines: 1})
			for line := 1; line < len(strips); line++ {
				strips[line].rail = rail{above: true, below: true}
			}
		}
		section.Blocks = append(section.Blocks, strips)
	}
	return section
}

func position(entry timeline.Entry) block {
	const column = 3
	title := strip{lines: 1, texts: []text{
		{column: column, runs: []run{{text: entry.Title, bold: true}}},
		right(run{text: entry.Period.String(), dim: true}),
	}}
	location := run{text: entry.Location, dim: true}
	places := lines(column, wrap([]run{{text: entry.Place(), url: entry.URL}}, columns-column-location.width()-3))
	places[0].texts = append(places[0].texts, right(location))

	strips := append(append(block{title}, places...), strip{lines: 0.5})
	for _, detail := range entry.Details {
		var runs []run
		if detail.Label != "" {
			runs = append(runs, run{text: detail.Label + ": ", dim: true})
		}
		for _, span := range detail.Text {
			runs = append(runs, run{text: span.Text, bold: span.Strong, url: span.URL})
		}
		strips = append(strips, lines(column, wrap(runs, columns-column))...)
	}
	return strips
}

func skills(groups []cv.SkillGroup) section {
	const itemsColumn = 28
	if len(groups) == 0 {
		return section{}
	}
	var all block
	for _, group := range groups {
		items := lines(itemsColumn, wrap([]run{{text: strings.Join(group.Items, ", ")}}, columns-itemsColumn))
		items[0].texts = append(items[0].texts, text{runs: []run{{text: group.Name}}})
		all = append(all, items...)
	}
	section := titled("Skills")
	section.Blocks = []block{all}
	return section
}

func publications(papers []cv.Publication) section {
	section := titled("Publications")
	section.Between = block{{lines: 0.5}}
	for _, paper := range papers {
		section.Blocks = append(section.Blocks, work(paper.Date, paper.Title, paper.Byline()+". "+paper.Venue()+". ", paper.Link()))
	}
	return section
}

func conferences(talks []cv.Talk) section {
	section := titled("Conferences")
	section.Between = block{{lines: 0.5}}
	for _, talk := range talks {
		section.Blocks = append(section.Blocks, work(talk.Date, talk.Title, talk.Byline()+". "+talk.Venue()+". ", talk.Source()))
	}
	return section
}

func work(date cv.Month, title, citation string, link cv.Link) block {
	const titleColumn = 9
	strips := lines(titleColumn, wrap([]run{{text: title, bold: true}}, columns-titleColumn))
	strips[0].texts = append(strips[0].texts, text{runs: []run{{text: date.String(), dim: true}}})
	return append(strips, lines(titleColumn, wrap([]run{{text: citation, dim: true}, {text: link.Label, url: link.URL}}, columns-titleColumn))...)
}

func lines(column int, wrapped [][]run) block {
	strips := make(block, len(wrapped))
	for index, runs := range wrapped {
		strips[index] = strip{lines: 1, texts: []text{{column: column, runs: runs}}}
	}
	return strips
}

func right(last run) text { return text{column: columns - last.width(), runs: []run{last}} }
