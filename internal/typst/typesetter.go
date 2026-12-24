package typst

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/mathml"
)

//go:embed helpers.typ
var helpers string

type Compiler interface {
	Version(ctx context.Context) (string, error)
	Compile(ctx context.Context, document string) (page, diagnostics string, err error)
}

type Cache interface {
	Load() (Record, error)
	Save(record Record) error
}

type TypesetterConfig struct {
	Preview bool
}

type TypesetterDeps struct {
	Compiler Compiler
	Cache    Cache
}

type Typesetter struct {
	preview  bool
	compiler Compiler
	cache    Cache
	unsaved  map[string]Entry
}

func NewTypesetter(cfg *TypesetterConfig, deps *TypesetterDeps) *Typesetter {
	return &Typesetter{preview: cfg.Preview, compiler: deps.Compiler, cache: deps.Cache}
}

func (t *Typesetter) VersionNotice(ctx context.Context) (string, error) {
	record, err := t.cache.Load()
	if err != nil || record.Version == "" {
		return "", err
	}
	installed, err := t.compiler.Version(ctx)
	if err != nil || installed == record.Version {
		return "", nil
	}
	return fmt.Sprintf("typst %s is installed, but the committed formulas come from %s, so the preview may differ from them; just typst refreshes them", installed, record.Version), nil
}

type request struct {
	order
	formula markdown.Formula
}

func (r request) failure(err error) error {
	return &markdown.Error{File: r.formula.File, Line: r.formula.Line, Err: err}
}

func (t *Typesetter) Refresh(ctx context.Context, formulas []markdown.Formula) error {
	requests, err := newRequests(formulas)
	if err != nil {
		return err
	}
	version, err := t.compiler.Version(ctx)
	if err != nil {
		return err
	}
	entries, err := t.compile(ctx, requests)
	if err != nil {
		return err
	}
	return t.cache.Save(Record{Version: version, Formulas: entries})
}

func (t *Typesetter) Typeset(ctx context.Context, formulas []markdown.Formula) (markdown.Math, error) {
	if len(formulas) == 0 {
		return typeset{}, nil
	}
	record, err := t.cache.Load()
	if err != nil || !t.preview {
		return typeset(record.Formulas), err
	}
	requests, err := newRequests(formulas)
	if err != nil {
		return nil, err
	}
	entries, unsaved := typeset{}, map[string]Entry{}
	var missing []request
	for _, wanted := range requests {
		if entry, saved := record.Formulas[wanted.key]; saved {
			entries[wanted.key] = entry
		} else if entry, known := t.unsaved[wanted.key]; known {
			unsaved[wanted.key] = entry
		} else {
			missing = append(missing, wanted)
		}
	}
	fresh, err := t.compile(ctx, missing)
	if err != nil {
		return nil, err
	}
	maps.Copy(unsaved, fresh)
	t.unsaved = unsaved
	maps.Copy(entries, unsaved)
	return entries, nil
}

func newRequests(formulas []markdown.Formula) ([]request, error) {
	var requests []request
	seen := map[string]bool{}
	for _, formula := range formulas {
		wanted := request{formula: formula}
		var err error
		if wanted.order, err = newOrder(formula.Source, formula.Display); err != nil {
			return nil, wanted.failure(err)
		}
		if !seen[wanted.key] {
			seen[wanted.key] = true
			requests = append(requests, wanted)
		}
	}
	return requests, nil
}

var resultPattern = regexp.MustCompile(`(?s)<article>(<math.*?</math>)</article>`)

func (t *Typesetter) compile(ctx context.Context, requests []request) (map[string]Entry, error) {
	entries := map[string]Entry{}
	if len(requests) == 0 {
		return entries, nil
	}
	document := helpers
	var starts []int
	for _, wanted := range requests {
		starts = append(starts, 1+strings.Count(document, "\n"))
		document += `#html.elem("article")[` + wanted.source + "]\n"
	}
	page, diagnostics, err := t.compiler.Compile(ctx, document)
	if ctx.Err() != nil {
		return nil, ctx.Err()
	}
	if problem := complaints(diagnostics, requests, starts); problem != nil {
		return nil, problem
	}
	if err != nil {
		return nil, requests[0].failure(fmt.Errorf("%w\n%s", err, strings.TrimSpace(diagnostics)))
	}
	results := resultPattern.FindAllStringSubmatch(page, -1)
	if len(results) != len(requests) {
		return nil, requests[0].failure(fmt.Errorf("typst returned %d formulas instead of %d", len(results), len(requests)))
	}
	for index, wanted := range requests {
		entries[wanted.key] = Entry{Source: wanted.source, MathML: results[index][1]}
	}
	return entries, nil
}

var (
	complaintPattern = regexp.MustCompile(`(?m)^(?:error|warning): (.+)$`)
	positionPattern  = regexp.MustCompile(`<stdin>:(\d+):\d+`)
)

// Typst only warns when its MathML export leaves something out of a formula, so
// every complaint about a formula counts. One raised inside a helper names the
// helper's line first and the formula that called it after.
func complaints(diagnostics string, requests []request, starts []int) error {
	var problems []error
	heads := complaintPattern.FindAllStringSubmatchIndex(diagnostics, -1)
	for index, head := range heads {
		end := len(diagnostics)
		if index+1 < len(heads) {
			end = heads[index+1][0]
		}
		if culprit, found := culpritOf(diagnostics[head[1]:end], starts); found {
			problems = append(problems, requests[culprit].failure(errors.New("typst: "+diagnostics[head[2]:head[3]])))
		}
	}
	return errors.Join(problems...)
}

func culpritOf(details string, starts []int) (culprit int, found bool) {
	for _, position := range positionPattern.FindAllStringSubmatch(details, -1) {
		line, err := strconv.Atoi(position[1])
		if err != nil || line < starts[0] {
			continue
		}
		after, exact := slices.BinarySearch(starts, line)
		if exact {
			return after, true
		}
		return after - 1, true
	}
	return 0, false
}

type typeset map[string]Entry

func (t typeset) Inline(source string) (mathml.Inline, error) {
	formula, _, err := t.find(source, false)
	if err != nil {
		return mathml.Inline{}, err
	}
	return formula.Inline(), nil
}

func (t typeset) Display(source string) (mathml.Equation, error) {
	formula, number, err := t.find(source, true)
	if err != nil {
		return mathml.Equation{}, err
	}
	return formula.Equation(number, false), nil
}

func (t typeset) find(source string, display bool) (*mathml.Node, string, error) {
	wanted, err := newOrder(source, display)
	if err != nil {
		return nil, "", err
	}
	entry, known := t[wanted.key]
	if !known {
		return nil, "", errors.New("the formula is not in typst-math.json; run just typst")
	}
	formula, err := mathml.Parse(entry.MathML)
	if err != nil {
		return nil, "", err
	}
	if err := adapt(formula); err != nil {
		return nil, "", err
	}
	return formula, wanted.number, formula.Refine()
}
