package content

import (
	"cmp"
	"fmt"
	"slices"

	"go.yaml.in/yaml/v3"

	"terbe.dev/site/internal/cv"
)

const present = "present"

type linkFields struct {
	Label string `yaml:"label"`
	URL   string `yaml:"url"`
}

type endValue struct {
	month   cv.Month
	ongoing bool
}

func (e *endValue) UnmarshalYAML(node *yaml.Node) (err error) {
	if node.Value == present {
		e.ongoing = true
		return nil
	}
	if e.month, err = cv.ParseMonth(node.Value); err != nil {
		return invalid(node, err)
	}
	return nil
}

type periodFields struct {
	Start monthValue `yaml:"start"`
	End   endValue   `yaml:"end"`
}

func (p periodFields) period() (cv.Period, error) {
	if err := require(requirement{"start", p.Start.Month != (cv.Month{})}, requirement{"end", p.End.ongoing || p.End.month != (cv.Month{})}); err != nil {
		return cv.Period{}, err
	}
	if p.End.ongoing {
		return cv.Ongoing(p.Start.Month), nil
	}
	return cv.Between(p.Start.Month, p.End.month)
}

type requirement struct {
	key string
	met bool
}

func require(requirements ...requirement) error {
	for _, required := range requirements {
		if !required.met {
			return fmt.Errorf("has no %s", required.key)
		}
	}
	return nil
}

func entryError(file, list string, index int, title proseValue, err error) error {
	if title != "" {
		return fmt.Errorf("%s:1: %s entry %d (%s) %w", file, list, index+1, title, err)
	}
	return fmt.Errorf("%s:1: %s entry %d %w", file, list, index+1, err)
}

type skillFields struct {
	Name  proseValue `yaml:"name"`
	Level int        `yaml:"level"`
}

type cvFields struct {
	Name       string       `yaml:"name"`
	Headline   proseValue   `yaml:"headline"`
	Email      string       `yaml:"email"`
	Links      []linkFields `yaml:"links"`
	Experience []struct {
		Role         proseValue `yaml:"role"`
		Organization proseValue `yaml:"organization"`
		Abbreviation string     `yaml:"abbreviation"`
		Unit         proseValue `yaml:"unit"`
		Location     string     `yaml:"location"`
		URL          string     `yaml:"url"`
		Summary      textValue  `yaml:"summary"`

		periodFields `yaml:",inline"`
	} `yaml:"experience"`
	Education []struct {
		Degree      proseValue `yaml:"degree"`
		Institution proseValue `yaml:"institution"`
		Location    string     `yaml:"location"`
		Details     []struct {
			Label proseValue `yaml:"label"`
			Text  textValue  `yaml:"text"`
		} `yaml:"details"`

		periodFields `yaml:",inline"`
	} `yaml:"education"`
	Publications []struct {
		Title   proseValue `yaml:"title"`
		Authors []string   `yaml:"authors"`
		Date    monthValue `yaml:"date"`
		Journal proseValue `yaml:"journal"`
		Volume  string     `yaml:"volume"`
		Issue   string     `yaml:"issue"`
		Pages   string     `yaml:"pages"`
		DOI     string     `yaml:"doi"`
	} `yaml:"publications"`
	Conferences []struct {
		Title    proseValue `yaml:"title"`
		Authors  []string   `yaml:"authors"`
		Date     monthValue `yaml:"date"`
		Event    proseValue `yaml:"event"`
		Location string     `yaml:"location"`
		Dates    proseValue `yaml:"dates"`
		Pages    string     `yaml:"pages"`
		DOI      string     `yaml:"doi"`
		Link     linkFields `yaml:"link"`
	} `yaml:"conferences"`
	Skills []struct {
		Group proseValue    `yaml:"group"`
		Items []skillFields `yaml:"items"`
	} `yaml:"skills"`
}

func parseCV(file string, data []byte) (cv.CV, error) {
	var fields cvFields
	if err := decodeYAML(file, 0, data, &fields); err != nil {
		return cv.CV{}, err
	}
	if fields.Name == "" || fields.Headline == "" || fields.Email == "" {
		return cv.CV{}, fmt.Errorf("%s:1: name, headline and email are required", file)
	}
	parsed := cv.CV{Name: fields.Name, Headline: string(fields.Headline), Email: fields.Email}
	for _, link := range fields.Links {
		parsed.Links = append(parsed.Links, cv.Link(link))
	}
	for index, job := range fields.Experience {
		err := require(requirement{"role", job.Role != ""}, requirement{"organization", job.Organization != ""})
		if err != nil {
			return cv.CV{}, entryError(file, "experience", index, job.Role, err)
		}
		period, err := job.period()
		if err != nil {
			return cv.CV{}, entryError(file, "experience", index, job.Role, err)
		}
		parsed.Experience = append(parsed.Experience, cv.Position{
			Role: string(job.Role), Organization: string(job.Organization), Abbreviation: job.Abbreviation, Unit: string(job.Unit),
			Location: job.Location, URL: job.URL, Period: period, Summary: job.Summary.Text,
		})
	}
	for index, study := range fields.Education {
		err := require(requirement{"degree", study.Degree != ""}, requirement{"institution", study.Institution != ""})
		if err != nil {
			return cv.CV{}, entryError(file, "education", index, study.Degree, err)
		}
		period, err := study.period()
		if err != nil {
			return cv.CV{}, entryError(file, "education", index, study.Degree, err)
		}
		degree := cv.Degree{Title: string(study.Degree), Institution: string(study.Institution), Location: study.Location, Period: period}
		for _, detail := range study.Details {
			degree.Details = append(degree.Details, cv.Detail{Label: string(detail.Label), Text: detail.Text.Text})
		}
		parsed.Education = append(parsed.Education, degree)
	}
	for index, paper := range fields.Publications {
		err := require(requirement{"title", paper.Title != ""}, requirement{"authors", len(paper.Authors) > 0},
			requirement{"date", paper.Date.Month != (cv.Month{})}, requirement{"journal", paper.Journal != ""})
		if err != nil {
			return cv.CV{}, entryError(file, "publications", index, paper.Title, err)
		}
		parsed.Publications = append(parsed.Publications, cv.Publication{
			Title: string(paper.Title), Authors: paper.Authors, Date: paper.Date.Month, Journal: string(paper.Journal),
			Volume: paper.Volume, Issue: paper.Issue, Pages: paper.Pages, DOI: paper.DOI,
		})
	}
	for index, talk := range fields.Conferences {
		err := require(requirement{"title", talk.Title != ""}, requirement{"authors", len(talk.Authors) > 0},
			requirement{"date", talk.Date.Month != (cv.Month{})}, requirement{"event", talk.Event != ""})
		if err != nil {
			return cv.CV{}, entryError(file, "conferences", index, talk.Title, err)
		}
		parsed.Talks = append(parsed.Talks, cv.Talk{
			Title: string(talk.Title), Authors: talk.Authors, Date: talk.Date.Month, Event: string(talk.Event), Location: talk.Location,
			Dates: string(talk.Dates), Pages: talk.Pages, DOI: talk.DOI, Link: cv.Link(talk.Link),
		})
	}
	for _, group := range fields.Skills {
		slices.SortStableFunc(group.Items, func(a, b skillFields) int {
			return cmp.Compare(b.Level, a.Level)
		})
		skills := cv.SkillGroup{Name: string(group.Group)}
		for _, item := range group.Items {
			skills.Items = append(skills.Items, string(item.Name))
		}
		parsed.Skills = append(parsed.Skills, skills)
	}
	return parsed, nil
}
