package content_test

import (
	"testing"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/content"
)

func today(t *testing.T) blog.Date {
	t.Helper()
	date, err := blog.ParseDate("2026-12-24")
	if err != nil {
		t.Fatal(err)
	}
	return date
}

func assertPublished(t *testing.T, text, want string, removedLine int) {
	t.Helper()
	published, err := content.Publish("content/posts/a.md", []byte(text), today(t))
	if err != nil {
		t.Fatal(err)
	}
	if string(published.Text) != want || published.RemovedLine != removedLine {
		t.Errorf("got %q without line %d", published.Text, published.RemovedLine)
	}
}

func assertNotPublished(t *testing.T, text string) {
	t.Helper()
	_, err := content.Publish("content/posts/a.md", []byte(text), today(t))
	want := "content/posts/a.md:1: the front matter needs date: and draft: true, each once and on a line of its own"
	if err == nil || err.Error() != want {
		t.Errorf("got %v", err)
	}
}

func TestPublishingChangesTheDateAndDraftAndNothingElse(t *testing.T) {
	t.Run("keeps comments, order and the body", func(t *testing.T) {
		assertPublished(t,
			"---\n# first\ndraft: true # soon\nsummary: S  \ndate: \"2025-01-02\" # begun\ntitle:   A\n---\n\ndraft: true\ndate: 2025-01-02\n---\nEnd",
			"---\n# first\nsummary: S  \ndate: \"2026-12-24\" # begun\ntitle:   A\n---\n\ndraft: true\ndate: 2025-01-02\n---\nEnd", 3)
	})
	t.Run("keeps Windows line endings", func(t *testing.T) {
		assertPublished(t, "---\r\ndate: 2025-01-02\r\ndraft: true\r\ntitle: A\r\n---\r\n\r\nBody\r\n", "---\r\ndate: 2026-12-24\r\ntitle: A\r\n---\r\n\r\nBody\r\n", 3)
	})
	t.Run("leaves nested keys alone", func(t *testing.T) {
		assertPublished(t, "---\ndate: 2025-01-02\nsummary: |\n  draft: true\n  date: 2025-01-02\ndraft: true\n---\n", "---\ndate: 2026-12-24\nsummary: |\n  draft: true\n  date: 2025-01-02\n---\n", 6)
	})
}

func TestFrontMatterThatCannotBeEditedByLineIsRefused(t *testing.T) {
	t.Run("all on one line", func(t *testing.T) { assertNotPublished(t, "---\n{title: A, date: 2025-01-02, draft: true}\n---\n") })
	t.Run("a value on the next line", func(t *testing.T) { assertNotPublished(t, "---\ndate: 2025-01-02\ndraft:\n  true\n---\n") })
	t.Run("a key twice", func(t *testing.T) {
		assertNotPublished(t, "---\ndate: 2025-01-02\ndraft: true\ntitle: \"A\ndraft: true\"\n---\n")
	})
}

func TestTheSummaryLineIsFoundInTheFrontMatter(t *testing.T) {
	if line := content.SummaryLine([]byte("---\r\ntitle: A\r\nsummary: TODO\r\n---\r\nsummary: B\r\n")); line != 3 {
		t.Errorf("got %d", line)
	}
}
