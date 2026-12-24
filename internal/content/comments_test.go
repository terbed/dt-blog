package content_test

import (
	"strings"
	"testing"
	"testing/fstest"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/content"
)

func parseBody(body string) (blog.Source, error) {
	files := site()
	files["posts/a.md"] = &fstest.MapFile{Data: []byte("---\ntitle: A\ndate: 2024-01-01\nsummary: S\n---\n" + body)}
	loaded, err := content.NewLoader(&content.LoaderDeps{Files: files}).Load()
	if err != nil {
		return blog.Source{}, err
	}
	return loaded.Library.Posts[0].Source, nil
}

func loadBody(t *testing.T, body string) (markdown, published string) {
	t.Helper()
	source, err := parseBody(body)
	if err != nil {
		t.Fatal(err)
	}
	return source.Markdown, source.Published
}

func assertHidden(t *testing.T, body string) {
	t.Helper()
	markdown, published := loadBody(t, body)
	if strings.Contains(markdown, "PRIVATE") || strings.Contains(published, "PRIVATE") {
		t.Errorf("published %q and %q", markdown, published)
	}
	if !strings.Contains(markdown, "public") || !strings.Contains(published, "public") {
		t.Errorf("lost the text around the comment: %q and %q", markdown, published)
	}
}

func assertRefused(t *testing.T, body, want string) {
	t.Helper()
	_, err := parseBody(body)
	assertFails(t, err, want)
}

func TestPrivateComments(t *testing.T) {
	t.Run("leave blank lines behind, so errors keep their line", func(t *testing.T) {
		markdown, _ := loadBody(t, "One\n\n<!-- private\nplan -->\n\nTwo\n")
		if markdown != "One\n\n\n\n\nTwo\n" {
			t.Errorf("got %q", markdown)
		}
	})
	t.Run("vanish from the published source", func(t *testing.T) {
		_, published := loadBody(t, "One\n\n<!-- private\nplan -->\n\nTwo <!-- x -->end\n")
		if published != "---\ntitle: A\ndate: 2024-01-01\nsummary: S\n---\nOne\n\nTwo end\n" {
			t.Errorf("got %q", published)
		}
	})
	t.Run("are code when they are inside code", func(t *testing.T) {
		body := "```html\n<!-- shown -->\n```\n\nUse `<!-- x -->`.\n"
		if markdown, _ := loadBody(t, body); markdown != body {
			t.Errorf("got %q", markdown)
		}
	})
}

func TestPrivateCommentsAreHidden(t *testing.T) {
	t.Run("after a stray backtick", func(t *testing.T) {
		assertHidden(t, "Press the ` key. <!-- PRIVATE --> public\n")
	})
	t.Run("after an escaped backtick", func(t *testing.T) {
		assertHidden(t, "The \\` key <!-- PRIVATE --> public\n")
	})
	t.Run("after a code span of three backticks that starts a line", func(t *testing.T) {
		assertHidden(t, "```code``` is inline\n\npublic\n\n<!-- PRIVATE -->\n")
	})
	t.Run("after a block that holds an opening fence", func(t *testing.T) {
		assertHidden(t, "```\n```python\n```\n\npublic\n\n<!-- PRIVATE -->\n")
	})
	t.Run("across a blank line in a paragraph", func(t *testing.T) {
		assertHidden(t, "public <!-- PRIVATE\n\nPRIVATE --> public\n")
	})
	t.Run("across a fence of their own, and after it", func(t *testing.T) {
		assertHidden(t, "public <!-- PRIVATE\n\n```\nPRIVATE\n\nPRIVATE -->\n\npublic <!-- PRIVATE -->\n")
	})
	t.Run("in raw HTML", func(t *testing.T) {
		assertHidden(t, "<div>\n<!-- PRIVATE -->\npublic <code><!-- PRIVATE --></code>\n</div>\n")
	})
	t.Run("in an attribute, a caption and a fence's title", func(t *testing.T) {
		assertHidden(t, "<p title=\"<!-- PRIVATE -->\">public</p>\n\n![a](/b.png \"c <!-- PRIVATE -->\")\n\n```go title=\"<!-- PRIVATE -->\"\n```\n")
	})
	t.Run("in quotations, lists, tables and notes", func(t *testing.T) {
		assertHidden(t, "> public <!-- PRIVATE -->\n\n- <!-- PRIVATE -->\n\n| a <!-- PRIVATE --> |\n|---|\n| `b` <!-- PRIVATE --> |\n\n[^1]: <!-- PRIVATE -->\n")
	})
	t.Run("with dashes inside", func(t *testing.T) {
		assertHidden(t, "public <!-- PRIVATE -- PRIVATE --- PRIVATE --->\n")
	})
	t.Run("when they open like an empty one", func(t *testing.T) {
		assertHidden(t, "public <!--> PRIVATE -->\n")
	})
}

func TestCommentsThatCannotBeHiddenForCertainStopTheBuild(t *testing.T) {
	t.Run("one that never closes", func(t *testing.T) {
		assertRefused(t, "One\n\n<!-- PRIVATE\nplan\n", "content/posts/a.md:8: this comment never closes")
	})
	t.Run("one that swallows the next", func(t *testing.T) {
		assertRefused(t, "<!-- PRIVATE\n\nan essay\n\n<!-- PRIVATE -->\n", "content/posts/a.md:6: another comment opens before this one closes")
	})
	t.Run("one that closes twice", func(t *testing.T) {
		assertRefused(t, "One\n<!-- PRIVATE --> PRIVATE -->\n", "content/posts/a.md:7: --> closes no comment")
	})
	t.Run("one that a code span cuts in two", func(t *testing.T) {
		assertRefused(t, "Press the ` key. <!-- the ` PRIVATE -->\n", "content/posts/a.md:6: --> closes no comment")
	})
	t.Run("one with a misspelt opening", func(t *testing.T) {
		assertRefused(t, "<! -- PRIVATE -->\n", "content/posts/a.md:6: --> closes no comment")
	})
	t.Run("one in a fence that never closes", func(t *testing.T) {
		assertRefused(t, "```\ncode\n\n<!-- PRIVATE -->\n", "content/posts/a.md:9: this comment is in a code block without a closing fence")
	})
	t.Run("one in a quoted fence that never closes", func(t *testing.T) {
		assertRefused(t, "> ```\n> <!-- PRIVATE -->\n\ntext\n", "content/posts/a.md:7: this comment is in a code block without a closing fence")
	})
	t.Run("one that its indentation makes code", func(t *testing.T) {
		assertRefused(t, "One\n\n    <!-- PRIVATE -->\n", "content/posts/a.md:8: this comment is in a code block without a closing fence")
	})
	t.Run("one that is only code in the published source", func(t *testing.T) {
		assertRefused(t, "`a <!-- PRIVATE\n\n--> `<!-- PRIVATE -->` c`\n", "content/posts/a.md:6: ")
	})
	t.Run("one that appears when another is cut", func(t *testing.T) {
		assertRefused(t, "public <!<!-- PRIVATE -->-- PRIVATE -->\n", "content/posts/a.md:6: taking a comment out here makes another one")
	})
	t.Run("one in the front matter", func(t *testing.T) {
		_, err := loadPost("posts/a.md", "title: A\ndate: 2024-01-01\nsummary: S <!-- PRIVATE -->\n")
		assertFails(t, err, "content/posts/a.md:4: the front matter is published")
	})
}

func TestCommentsInCodeAreShown(t *testing.T) {
	t.Run("in a list's fence, a tilde fence and a double backtick span", func(t *testing.T) {
		body := "- item\n\n  ```html\n  <!-- shown -->\n  ```\n\n~~~~\n<!-- shown\n~~~~\n\n``<!-- ` -->`` opens with `<!--` and closes with `-->`.\n"
		if markdown, published := loadBody(t, body); markdown != body || !strings.HasSuffix(published, body) {
			t.Errorf("got %q and %q", markdown, published)
		}
	})
}
