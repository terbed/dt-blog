package blog_test

import (
	"testing"

	"terbe.dev/site/internal/blog"
)

func library(t *testing.T) blog.Library {
	return blog.Library{Posts: []blog.Post{
		{Slug: "old", Published: date(t, "2020-01-01"), Tags: []string{"rust"}},
		{Slug: "tool", Section: blog.Projects, Published: date(t, "2022-01-01"), Tags: []string{"quant", "rust"}},
		{Slug: "new", Published: date(t, "2024-01-01"), Tags: []string{"finance"}},
		{Slug: "draft", Published: date(t, "2024-01-02"), Tags: []string{"finance"}, Draft: true},
	}}
}

func TestSectionsListTheirOwnPostsNewestFirst(t *testing.T) {
	posts := library(t).In(blog.Writing)
	if len(posts) != 3 || posts[0].Slug != "draft" || posts[1].Slug != "new" || posts[2].Slug != "old" {
		t.Errorf("got %v", posts)
	}
}

func TestVisibleLibraryHasNoTraceOfDrafts(t *testing.T) {
	visible := library(t).VisibleOn(date(t, "2026-01-01"))
	if len(visible.Posts) != 3 {
		t.Errorf("got %d posts", len(visible.Posts))
	}
	tags := visible.Tags()
	if tags[1].Name != "finance" || len(tags[1].Posts) != 1 {
		t.Errorf("the draft is counted: %v", tags[1])
	}
}

func TestTagsAreOrderedByUseThenName(t *testing.T) {
	tags := library(t).VisibleOn(date(t, "2026-01-01")).Tags()
	if len(tags) != 3 || tags[0].Name != "rust" || tags[1].Name != "finance" || tags[2].Name != "quant" {
		t.Errorf("got %v", tags)
	}
	if tags[0].Path() != "/tags/rust/" {
		t.Errorf("got %s", tags[0].Path())
	}
}

func TestTagsInASectionCountOnlyThatSection(t *testing.T) {
	tags := library(t).VisibleOn(date(t, "2026-01-01")).TagsIn(blog.Projects)
	if len(tags) != 2 || tags[1].Name != "rust" || len(tags[1].Posts) != 1 {
		t.Errorf("got %v", tags)
	}
}
