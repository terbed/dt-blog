package writing_test

import (
	"context"
	"errors"
	"io/fs"
	"strings"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/writing"
)

const preview = "http://127.0.0.1:8803"

type session struct {
	files   fstest.MapFS
	editor  string
	located error
	browser error
	created string
	awaited string
	opened  string
	edited  string
	output  strings.Builder
}

func newSession() *session {
	return &session{editor: "hx", files: fstest.MapFS{
		"content/posts/ema.md":     {},
		"content/posts/tool.md":    {},
		"content/projects/tool.md": {},
		"content/projects/kit.md":  {},
		"content/pages/about.md":   {},
	}}
}

func (s *session) File(section blog.Section, title string) (string, error) {
	if title == "…" {
		return "", errors.New("the title needs at least one letter or digit")
	}
	return "content/" + section.Folder() + "/" + strings.ReplaceAll(strings.ToLower(title), " ", "-") + ".md", nil
}

func (s *session) Draft(section blog.Section, title string) (string, error) {
	file, err := s.File(section, title)
	s.created = file
	return file, err
}

func (s *session) write(t *testing.T, section blog.Section, wanted string) error {
	t.Helper()
	desk := writing.NewDesk(&writing.DeskConfig{Root: "/home/blog", Editor: s.editor}, &writing.DeskDeps{
		Files:       fs.FS(s.files),
		Drafts:      s,
		Locate:      func(context.Context) (string, error) { return preview, s.located },
		AwaitPage:   func(_ context.Context, url string) { s.awaited = url },
		OpenBrowser: func(url string) error { s.opened = url; return s.browser },
		Edit:        func(editor, file string) error { s.edited = editor + " " + file; return nil },
		Output:      &s.output,
	})
	return desk.Write(t.Context(), section, wanted)
}

func assertOpens(t *testing.T, section blog.Section, wanted, file, page string) {
	t.Helper()
	session := newSession()
	err := session.write(t, section, wanted)
	if err != nil || session.created != "" || session.edited != "hx "+file || session.opened != preview+page {
		t.Errorf("created %q, edited %q, opened %q, %v", session.created, session.edited, session.opened, err)
	}
	if want := "opening " + file + "\npreview at " + preview + page + "; just down stops it\n"; session.output.String() != want {
		t.Errorf("printed %q", session.output.String())
	}
}

func assertDrafts(t *testing.T, section blog.Section, title, file, page string) {
	t.Helper()
	session := newSession()
	err := session.write(t, section, title)
	if err != nil || session.created != file || session.edited != "hx "+file || session.opened != preview+page || session.awaited != session.opened {
		t.Errorf("created %q, edited %q, opened %q, %v", session.created, session.edited, session.opened, err)
	}
	if want := "new draft " + file + "\npreview at " + preview + page + "; just down stops it\n"; session.output.String() != want {
		t.Errorf("printed %q", session.output.String())
	}
}

func TestATitleStartsADraft(t *testing.T) {
	t.Run("of a post", func(t *testing.T) {
		assertDrafts(t, blog.Writing, "On Time", "content/posts/on-time.md", "/writing/on-time/")
	})
	t.Run("of a project", func(t *testing.T) {
		assertDrafts(t, blog.Projects, "On Time", "content/projects/on-time.md", "/projects/on-time/")
	})
}

func TestAnExactSlugOpensWhatExists(t *testing.T) {
	t.Run("a post", func(t *testing.T) { assertOpens(t, blog.Writing, "ema", "content/posts/ema.md", "/writing/ema/") })
	t.Run("a project, without saying so", func(t *testing.T) {
		assertOpens(t, blog.Writing, "kit", "content/projects/kit.md", "/projects/kit/")
	})
	t.Run("the post when both exist", func(t *testing.T) {
		assertOpens(t, blog.Writing, "tool", "content/posts/tool.md", "/writing/tool/")
	})
	t.Run("the project when both exist and it is asked for", func(t *testing.T) {
		assertOpens(t, blog.Projects, "tool", "content/projects/tool.md", "/projects/tool/")
	})
}

func TestAPathOpensWhatExists(t *testing.T) {
	t.Run("from the repository", func(t *testing.T) {
		assertOpens(t, blog.Writing, "./content/posts/ema.md", "content/posts/ema.md", "/writing/ema/")
	})
	t.Run("from the root of the disk", func(t *testing.T) {
		assertOpens(t, blog.Writing, "/home/blog/content/projects/kit.md", "content/projects/kit.md", "/projects/kit/")
	})
}

func TestAnythingElseIsATitle(t *testing.T) {
	t.Run("part of a slug", func(t *testing.T) { assertDrafts(t, blog.Writing, "em", "content/posts/em.md", "/writing/em/") })
	t.Run("the slug of a project in capitals", func(t *testing.T) {
		assertDrafts(t, blog.Writing, "Kit", "content/posts/kit.md", "/writing/kit/")
	})
}

func TestATitleThatWasUsedOpensItsFile(t *testing.T) {
	session := newSession()
	err := session.write(t, blog.Writing, "EMA")
	if err != nil || session.created != "" || session.edited != "hx content/posts/ema.md" {
		t.Errorf("created %q, edited %q, %v", session.created, session.edited, err)
	}
	if !strings.HasPrefix(session.output.String(), "content/posts/ema.md already exists, so this opens it\n") {
		t.Errorf("printed %q", session.output.String())
	}
}

func TestWithoutAnEditorThePathAndTheAddressArePrinted(t *testing.T) {
	session := newSession()
	session.editor = ""
	err := session.write(t, blog.Writing, "ema")
	want := "content/posts/ema.md is ready; $VISUAL and $EDITOR are not set, so open it in your editor\npreview at " + preview + "/writing/ema/; just down stops it\n"
	if err != nil || session.edited != "" || session.output.String() != want {
		t.Errorf("edited %q, printed %q, %v", session.edited, session.output.String(), err)
	}
}

func TestABrowserThatDoesNotOpenDoesNotStopTheWriting(t *testing.T) {
	session := newSession()
	session.browser = errors.New("no display")
	err := session.write(t, blog.Writing, "ema")
	if err != nil || session.edited == "" || !strings.HasSuffix(session.output.String(), "the browser did not open (no display); open that address yourself\n") {
		t.Errorf("edited %q, printed %q, %v", session.edited, session.output.String(), err)
	}
}

func TestAPreviewThatDoesNotStartIsReported(t *testing.T) {
	session := newSession()
	session.located = errors.New("the preview did not start")
	if err := session.write(t, blog.Writing, "ema"); !errors.Is(err, session.located) || session.edited != "" {
		t.Errorf("edited %q, %v", session.edited, err)
	}
}

func TestATitleWithoutLettersIsRefused(t *testing.T) {
	session := newSession()
	if err := session.write(t, blog.Writing, "…"); err == nil || session.opened != "" {
		t.Errorf("opened %q, %v", session.opened, err)
	}
}
