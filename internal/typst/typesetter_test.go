package typst_test

import (
	"context"
	"errors"
	"strconv"
	"strings"
	"testing"

	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/typst"
)

type press struct {
	version     string
	page        string
	diagnostics string
	err         error
	documents   []string
}

func (p *press) Version(context.Context) (string, error) {
	if p.version == "" {
		return "", errors.New("the typst command is not installed")
	}
	return p.version, nil
}

func (p *press) Compile(_ context.Context, document string) (string, string, error) {
	p.documents = append(p.documents, document)
	return p.page, p.diagnostics, p.err
}

type shelf struct {
	typst.Record
	saves int
}

func (s *shelf) Load() (typst.Record, error) { return s.Record, nil }
func (s *shelf) Save(record typst.Record) error {
	s.Record = record
	s.saves++
	return nil
}

func inline(source string, line int) markdown.Formula {
	return markdown.Formula{Source: source, File: "post.md", Line: line}
}

func article(body string) string { return "<article><math>" + body + "</math></article>" }

func typesetter(compiler *press, cache *shelf) *typst.Typesetter {
	return typst.NewTypesetter(&typst.TypesetterConfig{Preview: true}, &typst.TypesetterDeps{Compiler: compiler, Cache: cache})
}

func filled(t *testing.T) *shelf {
	t.Helper()
	cache := &shelf{}
	compiler := &press{version: "0.15.1", page: article("<mi>x</mi>") + article("<mi>y</mi>")}
	if err := typesetter(compiler, cache).Refresh(t.Context(), []markdown.Formula{inline("x", 1), inline("y", 2)}); err != nil {
		t.Fatal(err)
	}
	return cache
}

func assertFails(t *testing.T, err error, want string) {
	t.Helper()
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("got error %v, want %s", err, want)
	}
}

func TestThePreviewSetsNewFormulasInOneRunAndKeepsThemInMemory(t *testing.T) {
	compiler := &press{page: article("<mi>a</mi>") + article("<mi>b</mi>")}
	cache := filled(t)
	preview := typesetter(compiler, cache)
	formulas := []markdown.Formula{inline("a", 1), inline("x", 2), inline("b", 3), inline("a", 4)}
	if _, err := preview.Typeset(t.Context(), formulas); err != nil {
		t.Fatal(err)
	}
	math, err := preview.Typeset(t.Context(), formulas)
	if err != nil {
		t.Fatal(err)
	}
	if formula, err := math.Inline("b"); err != nil || formula.Pieces[0] != `<math display="inline"><mi>b</mi></math>` {
		t.Errorf("got %+v, %v", formula, err)
	}
	if formula, err := math.Inline("x"); err != nil || !strings.Contains(formula.Pieces[0], "<mi>x</mi>") {
		t.Errorf("got %+v, %v", formula, err)
	}
	if len(compiler.documents) != 1 {
		t.Errorf("typst ran %d times", len(compiler.documents))
	}
	if cache.saves != 1 {
		t.Error("the preview wrote the cache")
	}
}

func TestABuildReadsTheCacheAndNothingElse(t *testing.T) {
	build := typst.NewTypesetter(&typst.TypesetterConfig{}, &typst.TypesetterDeps{Cache: filled(t)})
	math, err := build.Typeset(t.Context(), []markdown.Formula{inline("x", 1), inline("z", 2)})
	if err != nil {
		t.Fatal(err)
	}
	if formula, err := math.Inline("x"); err != nil || !strings.Contains(formula.Pieces[0], "<mi>x</mi>") {
		t.Errorf("got %+v, %v", formula, err)
	}
	_, err = math.Inline("z")
	assertFails(t, err, "the formula is not in typst-math.json; run just typst")
}

func TestARefreshStartsFromScratch(t *testing.T) {
	cache := filled(t)
	upgraded := &press{version: "0.16.0", page: article("<mi>z</mi>")}
	if err := typesetter(upgraded, cache).Refresh(t.Context(), []markdown.Formula{inline("z", 1), inline("z", 2)}); err != nil {
		t.Fatal(err)
	}
	if cache.Version != "0.16.0" || len(cache.Formulas) != 1 {
		t.Errorf("got %+v", cache.Record)
	}
}

func TestAFailedRefreshLeavesTheCacheAlone(t *testing.T) {
	cache := filled(t)
	err := typesetter(&press{version: "0.16.0", err: errors.New("exit status 1")}, cache).Refresh(t.Context(), []markdown.Formula{inline("z", 1)})
	if err == nil || cache.Version != "0.15.1" {
		t.Errorf("got %v and %s", err, cache.Version)
	}
}

func TestMistakesNameFileAndLine(t *testing.T) {
	t.Run("a complaint about the second of two formulas", func(t *testing.T) {
		probe := &press{version: "0.15.1", page: article("") + article("")}
		formulas := []markdown.Formula{inline("x", 7), inline("nope", 9)}
		if _, err := typesetter(probe, &shelf{}).Typeset(t.Context(), formulas); err != nil {
			t.Fatal(err)
		}
		line := strings.Count(probe.documents[0], "\n")
		compiler := &press{version: "0.15.1", diagnostics: "error: unknown variable: nope\n  ┌─ <stdin>:" + strconv.Itoa(line) + ":25\n", err: errors.New("exit status 1")}
		_, err := typesetter(compiler, &shelf{}).Typeset(t.Context(), formulas)
		assertFails(t, err, "post.md:9: typst: unknown variable: nope")
	})
	t.Run("something the export leaves out", func(t *testing.T) {
		compiler := &press{version: "0.15.1", page: article(""), diagnostics: "warning: cancel was ignored during MathML export\n   ┌─ <stdin>:99:3\n"}
		_, err := typesetter(compiler, &shelf{}).Typeset(t.Context(), []markdown.Formula{inline("cancel(x)", 7)})
		assertFails(t, err, "post.md:7: typst: cancel was ignored")
	})
	t.Run("a failure without a position", func(t *testing.T) {
		compiler := &press{version: "0.15.1", diagnostics: "error: no memory\n", err: errors.New("exit status 1")}
		_, err := typesetter(compiler, &shelf{}).Typeset(t.Context(), []markdown.Formula{inline("x", 7)})
		assertFails(t, err, "error: no memory")
	})
}

func TestAnotherTypstVersionIsAnnounced(t *testing.T) {
	notice, err := typesetter(&press{version: "0.16.0"}, filled(t)).VersionNotice(t.Context())
	if err != nil || !strings.Contains(notice, "typst 0.16.0 is installed") || !strings.Contains(notice, "come from 0.15.1") {
		t.Errorf("got %q, %v", notice, err)
	}
}

func TestThereIsNothingToAnnounce(t *testing.T) {
	t.Run("for the same version", func(t *testing.T) {
		if notice, err := typesetter(&press{version: "0.15.1"}, filled(t)).VersionNotice(t.Context()); notice != "" || err != nil {
			t.Errorf("got %q, %v", notice, err)
		}
	})
	t.Run("without typst", func(t *testing.T) {
		if notice, err := typesetter(&press{}, filled(t)).VersionNotice(t.Context()); notice != "" || err != nil {
			t.Errorf("got %q, %v", notice, err)
		}
	})
}
