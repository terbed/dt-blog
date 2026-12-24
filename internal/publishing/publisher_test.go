package publishing_test

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/content"
	"terbe.dev/site/internal/publishing"
)

const (
	file  = "content/posts/ema.md"
	cache = "typst-math.json"
	draft = "---\ntitle: EMA\ndate: 2025-01-02\nsummary: S\ndraft: true\n---\n\nBody.\n"
	ready = "---\ntitle: EMA\ndate: 2026-12-24\nsummary: S\n---\n\nBody.\n"
)

type repository struct {
	files    fstest.MapFS
	posts    []blog.Post
	calls    []string
	writeErr error
	refresh  func() error
	check    func(ctx context.Context) error
	output   strings.Builder
}

func newRepository() *repository {
	return &repository{
		files: fstest.MapFS{file: {Data: []byte(draft)}, cache: {Data: []byte("old")}},
		posts: []blog.Post{
			{Slug: "ema", Draft: true, Summary: "S", Source: blog.Source{File: file, Notation: blog.LaTeX}},
			{Slug: "out", Published: blog.DateOf(time.Date(2024, 10, 20, 0, 0, 0, 0, time.UTC)), Source: blog.Source{File: "content/posts/out.md"}},
			{Slug: "kit", Draft: true, Section: blog.Projects, Source: blog.Source{File: "content/projects/kit.md"}},
		},
		refresh: func() error { return nil },
		check:   func(context.Context) error { return nil },
	}
}

func (r *repository) Load() (content.Content, error) {
	zone, err := time.LoadLocation("Europe/Budapest")
	return content.Content{Site: blog.Site{Zone: zone}, Library: blog.Library{Posts: r.posts}}, err
}

func (r *repository) Write(name string, data []byte) error {
	r.calls = append(r.calls, "write "+name)
	r.files[name] = &fstest.MapFile{Data: data}
	return r.writeErr
}

func (r *repository) text(name string) string { return string(r.files[name].Data) }

func (r *repository) publish(ctx context.Context, slug string) error {
	return publishing.NewPublisher(&publishing.PublisherConfig{TypstCache: cache}, &publishing.PublisherDeps{
		Loader:       r,
		Files:        fs.FS(r.files),
		Target:       r,
		Now:          func() time.Time { return time.Date(2026, 12, 23, 23, 30, 0, 0, time.UTC) },
		RefreshTypst: func(context.Context) error { r.calls = append(r.calls, "typst"); return r.refresh() },
		Check:        func(ctx context.Context) error { r.calls = append(r.calls, "check "+r.text(file)); return r.check(ctx) },
		Output:       &r.output,
	}).Publish(ctx, slug)
}

func assertRefuses(t *testing.T, r *repository, slug, want string) {
	t.Helper()
	err := r.publish(t.Context(), slug)
	if err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
	if r.text(file) != draft || r.text(cache) != "old" {
		t.Errorf("left %q and %q", r.text(file), r.text(cache))
	}
}

func TestADraftIsPublishedAfterTheCheck(t *testing.T) {
	r := newRepository()
	if err := r.publish(t.Context(), "ema"); err != nil {
		t.Fatal(err)
	}
	if calls := strings.Join(r.calls, "|"); calls != "write "+file+"|check "+ready || r.text(file) != ready {
		t.Errorf("did %q", calls)
	}
	want := "checking content/posts/ema.md with just check\n" +
		"content/posts/ema.md is ready to go live: draft: true is gone and the date is 2026-12-24\n" +
		"next: commit content/posts/ema.md, then push to main, which deploys it\n"
	if r.output.String() != want {
		t.Errorf("printed %q", r.output.String())
	}
}

func TestATypstPostRefreshesItsFormulasBeforeTheCheck(t *testing.T) {
	r := newRepository()
	r.posts[0].Source.Notation = blog.Typst
	r.refresh = func() error { r.files[cache] = &fstest.MapFile{Data: []byte("new")}; return nil }
	if err := r.publish(t.Context(), "ema"); err != nil {
		t.Fatal(err)
	}
	if calls := strings.Join(r.calls, "|"); calls != "write "+file+"|typst|check "+ready {
		t.Errorf("did %q", calls)
	}
	if !strings.HasSuffix(r.output.String(), "next: commit content/posts/ema.md and typst-math.json, then push to main, which deploys them\n") {
		t.Errorf("printed %q", r.output.String())
	}
}

func TestThePostsMediaIsToBeCommittedToo(t *testing.T) {
	t.Run("beside the post", func(t *testing.T) {
		r := newRepository()
		r.files["content/media/ema/plot.png"] = &fstest.MapFile{}
		assertNext(t, r, "next: commit content/posts/ema.md and content/media/ema/, then push to main, which deploys them\n")
	})
	t.Run("beside the post and its formulas", func(t *testing.T) {
		r := newRepository()
		r.files["content/media/ema/plot.png"] = &fstest.MapFile{}
		r.posts[0].Source.Notation = blog.Typst
		r.refresh = func() error { r.files[cache] = &fstest.MapFile{Data: []byte("new")}; return nil }
		assertNext(t, r, "next: commit content/posts/ema.md, content/media/ema/ and typst-math.json, then push to main, which deploys them\n")
	})
	t.Run("but not that of another post", func(t *testing.T) {
		r := newRepository()
		r.files["content/media/ema-2/plot.png"] = &fstest.MapFile{}
		assertNext(t, r, "next: commit content/posts/ema.md, then push to main, which deploys it\n")
	})
}

func assertNext(t *testing.T, r *repository, want string) {
	t.Helper()
	if err := r.publish(t.Context(), "ema"); err != nil || !strings.HasSuffix(r.output.String(), want) {
		t.Errorf("printed %q, %v", r.output.String(), err)
	}
}

func TestFormulasThatDidNotChangeAreNotToBeCommitted(t *testing.T) {
	r := newRepository()
	r.posts[0].Source.Notation = blog.Typst
	if err := r.publish(t.Context(), "ema"); err != nil || strings.Contains(r.output.String(), cache) {
		t.Errorf("printed %q, %v", r.output.String(), err)
	}
}

func TestAFailedPublishPutsEverythingBack(t *testing.T) {
	t.Run("after the check, with line numbers of the file as it is again", func(t *testing.T) {
		r := newRepository()
		r.posts[0].Source.Notation = blog.Typst
		r.refresh = func() error { r.files[cache] = &fstest.MapFile{Data: []byte("new")}; return nil }
		r.check = func(context.Context) error {
			return errors.New("content/posts/ema.md:4: a\ncontent/posts/ema.md:7: b\ncontent/posts/out.md:7: c")
		}
		assertRefuses(t, r, "ema", "ema is not published and its file is as it was: content/posts/ema.md:4: a\ncontent/posts/ema.md:8: b\ncontent/posts/out.md:7: c")
	})
	t.Run("after Typst", func(t *testing.T) {
		r := newRepository()
		r.posts[0].Source.Notation = blog.Typst
		r.refresh = func() error { return errors.New("typst is not installed") }
		assertRefuses(t, r, "ema", "ema is not published and its file is as it was: typst is not installed")
	})
	t.Run("after an interrupt", func(t *testing.T) {
		r := newRepository()
		ctx, cancel := context.WithCancel(t.Context())
		r.check = func(ctx context.Context) error { cancel(); return ctx.Err() }
		if err := r.publish(ctx, "ema"); err == nil || err.Error() != "ema is not published and its file is as it was: interrupted" || r.text(file) != draft {
			t.Errorf("left %q, %v", r.text(file), err)
		}
	})
}

func TestWhatTheAuthorWroteDuringTheCheckIsKept(t *testing.T) {
	r := newRepository()
	r.check = func(context.Context) error {
		r.files[file] = &fstest.MapFile{Data: []byte("typed meanwhile")}
		return errors.New("a test failed")
	}
	err := r.publish(t.Context(), "ema")
	want := "content/posts/ema.md was edited during the check, so it was not put back; add draft: true to it again: a test failed"
	if err == nil || err.Error() != want || r.text(file) != "typed meanwhile" {
		t.Errorf("left %q, %v", r.text(file), err)
	}
}

func TestAPublishedPostIsLeftAlone(t *testing.T) {
	r := newRepository()
	err := r.publish(t.Context(), "out")
	if err != nil || len(r.calls) != 0 || r.output.String() != "out is already published, dated 2024-10-20; nothing changed\n" {
		t.Errorf("did %q, printed %q, %v", r.calls, r.output.String(), err)
	}
}

func TestTheDraftIsMeantWhenAPublishedPostSharesItsSlug(t *testing.T) {
	r := newRepository()
	r.posts = append([]blog.Post{{Slug: "ema", Source: blog.Source{File: "content/projects/ema.md"}}}, r.posts...)
	if err := r.publish(t.Context(), "ema"); err != nil || r.text(file) != ready {
		t.Errorf("left %q, %v", r.text(file), err)
	}
}

func TestAnUnknownSlugNamesTheDrafts(t *testing.T) {
	t.Run("that exist", func(t *testing.T) {
		assertRefuses(t, newRepository(), "em", `no post or project has the slug "em"; the drafts are: ema, kit`)
	})
	t.Run("or says there are none", func(t *testing.T) {
		r := newRepository()
		r.posts = nil
		assertRefuses(t, r, "em", `no post or project has the slug "em", and there are no drafts; just write "Title" starts one`)
	})
}

func TestAPlaceholderSummaryIsRefusedAtItsLine(t *testing.T) {
	r := newRepository()
	r.posts[0].Summary = "TODO one or two sentences"
	assertRefuses(t, r, "ema", "content/posts/ema.md:4: write the summary, then publish again")
	if len(r.calls) != 0 {
		t.Errorf("did %q", r.calls)
	}
}
