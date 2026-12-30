package blog

import "time"

type Site struct {
	Title       string
	Wordmark    string
	Tagline     string
	Manual      string
	Description string
	Author      string
	BaseURL     string
	Source      string
	Language    string
	Zone        *time.Location
	Licence     Licence
	Social      Social
	Giscus      Giscus
	Newsletter  Newsletter
	FeedTitle   string
	FormerCVs   []string
	Tags        []string
}

func (s Site) Today(now time.Time) Date { return DateOf(now.In(s.Zone)) }

func (s Site) URL(path string) string { return s.BaseURL + path }

type Licence struct {
	Name string
	URL  string
}

type Social struct {
	GitHub   string
	X        string
	LinkedIn string
	Email    string
	Coffee   string
}

type Giscus struct {
	Repository   string
	RepositoryID string
	Category     string
	CategoryID   string
}

const GiscusOrigin = "https://giscus.app"

func (g Giscus) Configured() bool {
	return g.Repository != "" && g.RepositoryID != "" && g.Category != "" && g.CategoryID != ""
}

func (g Giscus) DiscussionsURL() string {
	return "https://github.com/" + g.Repository + "/discussions"
}

type Newsletter struct {
	Action        string
	EmailField    string
	HoneypotField string
}

func (n Newsletter) Configured() bool { return n.Action != "" }
