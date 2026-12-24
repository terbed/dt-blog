package content

import (
	"errors"
	"fmt"
	"path"
	"regexp"
	"slices"
	"strings"

	"terbe.dev/site/internal/blog"
)

const frontMatterFence = "---\n"

var slugPattern = regexp.MustCompile(`^[a-z0-9]+(?:-[a-z0-9]+)*$`)

type frontMatter struct {
	Title   proseValue    `yaml:"title"`
	Date    dateValue     `yaml:"date"`
	Updated dateValue     `yaml:"updated"`
	Tags    []tagValue    `yaml:"tags"`
	Summary proseValue    `yaml:"summary"`
	Draft   bool          `yaml:"draft"`
	Toc     *bool         `yaml:"toc"`
	Math    notationValue `yaml:"math"`
	Aliases []aliasValue  `yaml:"aliases"`
	Project *struct {
		Period proseValue  `yaml:"period"`
		Status statusValue `yaml:"status"`
		Repo   string      `yaml:"repo"`
		Role   proseValue  `yaml:"role"`
		Stack  []string    `yaml:"stack"`
	} `yaml:"project"`
}

func parsePost(file string, section blog.Section, text string) (blog.Post, error) {
	header, source, err := parseMarkdownFile(file, text)
	if err != nil {
		return blog.Post{}, err
	}
	slug := strings.TrimSuffix(path.Base(file), ".md")
	if !slugPattern.MatchString(slug) {
		return blog.Post{}, fmt.Errorf("%s:1: the file name must be lower-kebab-case", file)
	}
	if !header.Draft && strings.HasPrefix(string(header.Summary), blog.SummaryPlaceholder) {
		return blog.Post{}, fmt.Errorf("%s:1: write the summary before publishing", file)
	}
	post := blog.Post{
		Section: section, Slug: slug, Title: string(header.Title),
		Published: header.Date.Date, Updated: header.Updated.Date,
		Summary: string(header.Summary), Draft: header.Draft, OutlineRule: outlineRule(header.Toc), Source: source,
	}
	for _, tag := range header.Tags {
		if slices.Contains(post.Tags, string(tag)) {
			return blog.Post{}, fmt.Errorf("%s:1: tag %q is listed twice", file, tag)
		}
		post.Tags = append(post.Tags, string(tag))
	}
	for _, alias := range header.Aliases {
		post.Aliases = append(post.Aliases, string(alias))
	}
	if header.Project != nil {
		if section != blog.Projects {
			return blog.Post{}, fmt.Errorf("%s:1: only files in projects/ may have a project block", file)
		}
		post.Project = &blog.Project{
			Period: string(header.Project.Period), Status: header.Project.Status.Status,
			Repository: header.Project.Repo, Role: string(header.Project.Role), Stack: header.Project.Stack,
		}
	}
	return post, nil
}

func parsePage(file, text string) (blog.Page, error) {
	header, source, err := parseMarkdownFile(file, text)
	if err != nil {
		return blog.Page{}, err
	}
	return blog.Page{Title: string(header.Title), Updated: header.Date.Date, Summary: string(header.Summary), Source: source}, nil
}

func parseMarkdownFile(file, text string) (frontMatter, blog.Source, error) {
	text = strings.ReplaceAll(text, "\r\n", "\n")
	header, body, err := splitFrontMatter(text)
	if err != nil {
		return frontMatter{}, blog.Source{}, fmt.Errorf("%s:1: %w", file, err)
	}
	fields := frontMatter{Math: notationValue{blog.LaTeX}}
	if err := decodeYAML(file, 1, []byte(header), &fields); err != nil {
		return frontMatter{}, blog.Source{}, err
	}
	if missing := fields.missing(); missing != "" {
		return frontMatter{}, blog.Source{}, fmt.Errorf("%s:1: the front matter has no %s", file, missing)
	}
	head := frontMatterFence + header + frontMatterFence
	if before, _, found := strings.Cut(head, commentOpens); found {
		return frontMatter{}, blog.Source{}, fmt.Errorf("%s:%d: the front matter is published, so a comment here would be too", file, 1+strings.Count(before, "\n"))
	}
	firstLine := 1 + strings.Count(head, "\n")
	blanked, published, err := commentHider{file: file, firstLine: firstLine}.hide(body)
	if err != nil {
		return frontMatter{}, blog.Source{}, err
	}
	return fields, blog.Source{
		File: file, Markdown: blanked, Published: head + published, FirstLine: firstLine, Notation: fields.Math.Notation,
	}, nil
}

func splitFrontMatter(text string) (header, body string, err error) {
	rest, found := strings.CutPrefix(text, frontMatterFence)
	if !found {
		return "", "", errors.New("the file must start with --- and front matter")
	}
	if !strings.HasSuffix(rest, "\n") {
		rest += "\n"
	}
	header, body, found = strings.Cut(rest, "\n"+frontMatterFence)
	if !found {
		return "", "", errors.New("the front matter never closes with ---")
	}
	return header + "\n", body, nil
}

func (f frontMatter) missing() string {
	switch {
	case f.Title == "":
		return "title"
	case f.Date.IsZero():
		return "date"
	case f.Summary == "":
		return "summary"
	default:
		return ""
	}
}

func outlineRule(requested *bool) blog.OutlineRule {
	switch {
	case requested == nil:
		return blog.OutlineWhenLong
	case *requested:
		return blog.OutlineAlways
	default:
		return blog.OutlineNever
	}
}
