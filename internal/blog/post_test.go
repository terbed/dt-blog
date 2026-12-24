package blog_test

import (
	"testing"

	"terbe.dev/site/internal/blog"
)

func date(t *testing.T, text string) blog.Date {
	t.Helper()
	parsed, err := blog.ParseDate(text)
	if err != nil {
		t.Fatal(err)
	}
	return parsed
}

func TestPostVisibility(t *testing.T) {
	today := date(t, "2026-06-01")

	t.Run("a post dated today is public", func(t *testing.T) {
		if !(blog.Post{Published: today}).VisibleOn(today) {
			t.Error("hidden")
		}
	})
	t.Run("a post dated tomorrow is not", func(t *testing.T) {
		if (blog.Post{Published: date(t, "2026-06-02")}).VisibleOn(today) {
			t.Error("visible")
		}
	})
	t.Run("a draft is never public", func(t *testing.T) {
		if (blog.Post{Published: date(t, "2020-01-01"), Draft: true}).VisibleOn(today) {
			t.Error("visible")
		}
	})
}

func TestDiscussionTerm(t *testing.T) {
	t.Run("the first alias keeps old threads attached", func(t *testing.T) {
		post := blog.Post{Slug: "ema", Aliases: []string{"/blog/posts/ema", "/other"}}
		if post.DiscussionTerm() != "blog/posts/ema" {
			t.Errorf("got %q", post.DiscussionTerm())
		}
	})
	t.Run("a new post uses its own pathname", func(t *testing.T) {
		post := blog.Post{Section: blog.Projects, Slug: "finmlkit"}
		if post.DiscussionTerm() != "projects/finmlkit" {
			t.Errorf("got %q", post.DiscussionTerm())
		}
	})
}

func TestContentsRules(t *testing.T) {
	t.Run("automatic contents need three sections", func(t *testing.T) {
		if blog.OutlineWhenLong.ShownFor(2) || !blog.OutlineWhenLong.ShownFor(3) {
			t.Error("the threshold is not three")
		}
	})
	t.Run("requested contents need something to list", func(t *testing.T) {
		if blog.OutlineAlways.ShownFor(0) || !blog.OutlineAlways.ShownFor(1) {
			t.Error("requested contents ignored")
		}
	})
	t.Run("declined contents never appear", func(t *testing.T) {
		if blog.OutlineNever.ShownFor(20) {
			t.Error("shown")
		}
	})
}
