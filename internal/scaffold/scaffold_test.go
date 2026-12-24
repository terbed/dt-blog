package scaffold_test

import (
	"testing"
	"time"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/scaffold"
)

type folder map[string]string

func (f folder) Create(name string, data []byte) error {
	f[name] = string(data)
	return nil
}

func budapest() (blog.Site, error) {
	zone, err := time.LoadLocation("Europe/Budapest")
	return blog.Site{Zone: zone}, err
}

func draft(t *testing.T, section blog.Section, title string) (file, text string) {
	t.Helper()
	files := folder{}
	now := func() time.Time { return time.Date(2026, 12, 23, 23, 30, 0, 0, time.UTC) }
	file, err := scaffold.New(&scaffold.Deps{Output: files, Site: budapest, Now: now}).Draft(section, title)
	if err != nil {
		t.Fatal(err)
	}
	return file, files[file]
}

func TestANewPostStartsAsADraftDatedTodayInTheSitesTimezone(t *testing.T) {
	file, text := draft(t, blog.Writing, `Why "dt" is small`)
	if file != "content/posts/why-dt-is-small.md" {
		t.Errorf("got %s", file)
	}
	want := `---
title: "Why \"dt\" is small"
date: 2026-12-24
tags: []
summary: TODO one or two sentences for lists, the feed and search engines.
draft: true
---

`
	if text != want {
		t.Errorf("got %s", text)
	}
}

func TestANewProjectHasAProjectBlock(t *testing.T) {
	file, text := draft(t, blog.Projects, "Tool")
	if file != "content/projects/tool.md" || len(text) == 0 {
		t.Errorf("got %s", file)
	}
}

func TestSlugs(t *testing.T) {
	t.Run("lose Hungarian accents, not letters", func(t *testing.T) {
		if got := scaffold.Slug("Hűtő és fűtő: Eötvös"); got != "huto-es-futo-eotvos" {
			t.Errorf("got %s", got)
		}
	})
	t.Run("close up apostrophes", func(t *testing.T) {
		if got := scaffold.Slug("Hunter’s EMA"); got != "hunters-ema" {
			t.Errorf("got %s", got)
		}
	})
}

func TestATitleWithoutLettersIsRefused(t *testing.T) {
	if _, err := scaffold.New(&scaffold.Deps{Output: folder{}, Site: budapest, Now: time.Now}).Draft(blog.Writing, "…"); err == nil {
		t.Error("accepted")
	}
}
