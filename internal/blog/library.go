package blog

import (
	"cmp"
	"slices"
)

type Page struct {
	Title   string
	Updated Date
	Summary string
	Source  Source
}

type Library struct {
	Posts []Post
	About Page
}

func (l Library) VisibleOn(today Date) Library {
	l.Posts = slices.DeleteFunc(slices.Clone(l.Posts), func(post Post) bool { return !post.VisibleOn(today) })
	return l
}

func (l Library) In(section Section) []Post {
	return newestFirst(l.Posts, func(post Post) bool { return post.Section == section })
}

func (l Library) Newest() []Post {
	return newestFirst(l.Posts, func(Post) bool { return true })
}

type Tag struct {
	Name  string
	Posts []Post
}

func (t Tag) Path() string { return TagPath(t.Name) }

func TagPath(name string) string { return "/tags/" + name + "/" }

func (l Library) TagsIn(section Section) []Tag {
	return Library{Posts: l.In(section)}.Tags()
}

func (l Library) Tags() []Tag {
	byName := map[string][]Post{}
	for _, post := range l.Newest() {
		for _, name := range post.Tags {
			byName[name] = append(byName[name], post)
		}
	}
	tags := make([]Tag, 0, len(byName))
	for name, posts := range byName {
		tags = append(tags, Tag{Name: name, Posts: posts})
	}
	slices.SortFunc(tags, func(a, b Tag) int {
		return cmp.Or(cmp.Compare(len(b.Posts), len(a.Posts)), cmp.Compare(a.Name, b.Name))
	})
	return tags
}

func newestFirst(posts []Post, keep func(Post) bool) []Post {
	var kept []Post
	for _, post := range posts {
		if keep(post) {
			kept = append(kept, post)
		}
	}
	slices.SortFunc(kept, func(a, b Post) int {
		return cmp.Or(b.Published.MidnightUTC().Compare(a.Published.MidnightUTC()), cmp.Compare(a.Slug, b.Slug))
	})
	return kept
}
