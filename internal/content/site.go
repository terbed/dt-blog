package content

import (
	"fmt"
	"strings"

	"terbe.dev/site/internal/blog"
)

type siteFields struct {
	Title       string     `yaml:"title"`
	Wordmark    string     `yaml:"wordmark"`
	Tagline     proseValue `yaml:"tagline"`
	Manual      proseValue `yaml:"manual"`
	Description proseValue `yaml:"description"`
	Author      string     `yaml:"author"`
	BaseURL     string     `yaml:"base_url"`
	Source      string     `yaml:"source"`
	Language    string     `yaml:"language"`
	Timezone    zoneValue  `yaml:"timezone"`
	Licence     struct {
		Name string `yaml:"name"`
		URL  string `yaml:"url"`
	} `yaml:"licence"`
	Social struct {
		GitHub   string `yaml:"github"`
		X        string `yaml:"x"`
		LinkedIn string `yaml:"linkedin"`
		Email    string `yaml:"email"`
		Coffee   string `yaml:"coffee"`
	} `yaml:"social"`
	Giscus struct {
		Repo       string `yaml:"repo"`
		RepoID     string `yaml:"repo_id"`
		Category   string `yaml:"category"`
		CategoryID string `yaml:"category_id"`
	} `yaml:"giscus"`
	Newsletter struct {
		Action        string `yaml:"action"`
		EmailField    string `yaml:"email_field"`
		HoneypotField string `yaml:"honeypot_field"`
	} `yaml:"newsletter"`
	FormerCVs []string   `yaml:"former_cvs"`
	Tags      []tagValue `yaml:"tags"`
	Feed      struct {
		Title string `yaml:"title"`
	} `yaml:"feed"`
}

func parseSite(file string, data []byte) (blog.Site, error) {
	var fields siteFields
	if err := decodeYAML(file, 0, data, &fields); err != nil {
		return blog.Site{}, err
	}
	switch {
	case fields.Title == "" || fields.Wordmark == "" || fields.Author == "" || fields.Manual == "" || fields.Description == "" || fields.Language == "" || fields.Timezone.Location == nil || fields.Feed.Title == "":
		return blog.Site{}, fmt.Errorf("%s:1: title, wordmark, author, manual, description, language, timezone and feed.title are required", file)
	case !strings.HasPrefix(fields.BaseURL, "https://") || strings.HasSuffix(fields.BaseURL, "/"):
		return blog.Site{}, fmt.Errorf("%s:1: base_url must start with https:// and not end with /", file)
	case fields.Source != "" && !strings.HasPrefix(fields.Source, "https://"):
		return blog.Site{}, fmt.Errorf("%s:1: source must start with https://", file)
	case fields.Social.Coffee != "" && !strings.HasPrefix(fields.Social.Coffee, "https://"):
		return blog.Site{}, fmt.Errorf("%s:1: social.coffee must start with https://", file)
	case fields.Licence.Name == "" || !strings.HasPrefix(fields.Licence.URL, "https://"):
		return blog.Site{}, fmt.Errorf("%s:1: licence needs a name and a url that starts with https://", file)
	case fields.Giscus.Repo == "":
		return blog.Site{}, fmt.Errorf("%s:1: giscus.repo is required", file)
	case fields.Newsletter.Action != "" && !strings.HasPrefix(fields.Newsletter.Action, "https://"):
		return blog.Site{}, fmt.Errorf("%s:1: newsletter.action must start with https://", file)
	case fields.Newsletter.Action != "" && fields.Newsletter.EmailField == "":
		return blog.Site{}, fmt.Errorf("%s:1: newsletter.email_field is required with an action", file)
	}
	tags := make([]string, len(fields.Tags))
	for index, tag := range fields.Tags {
		tags[index] = string(tag)
	}
	return blog.Site{
		Title: fields.Title, Wordmark: fields.Wordmark, Tagline: string(fields.Tagline), Manual: string(fields.Manual), Description: string(fields.Description), Author: fields.Author,
		BaseURL: fields.BaseURL, Source: fields.Source, Language: fields.Language, Zone: fields.Timezone.Location, FeedTitle: fields.Feed.Title, FormerCVs: fields.FormerCVs,
		Licence:    blog.Licence(fields.Licence),
		Social:     blog.Social(fields.Social),
		Giscus:     blog.Giscus{Repository: fields.Giscus.Repo, RepositoryID: fields.Giscus.RepoID, Category: fields.Giscus.Category, CategoryID: fields.Giscus.CategoryID},
		Newsletter: blog.Newsletter{Action: fields.Newsletter.Action, EmailField: fields.Newsletter.EmailField, HoneypotField: fields.Newsletter.HoneypotField},
		Tags:       tags,
	}, nil
}
