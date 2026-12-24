package latex

import (
	"errors"
	"fmt"
	"regexp"
	"strings"

	"github.com/wyatt915/treeblood"

	"terbe.dev/site/internal/mathml"
)

type Renderer struct {
	engine *treeblood.Pitziil
}

func NewRenderer() *Renderer {
	engine := treeblood.NewPitziil(nil)
	engine.PrintOneLine = true
	return &Renderer{engine: engine}
}

var (
	tagPattern        = regexp.MustCompile(`\\tag\{([^}]*)\}`)
	noNumberPattern   = regexp.MustCompile(`\\(?:notag|nonumber)\b`)
	annotationPattern = regexp.MustCompile(`(?s)<annotation.*</annotation>`)
	colourPattern     = regexp.MustCompile(`\\color(\{[a-zA-Z]+\}\{)`)
)

func (r *Renderer) Inline(source string) (mathml.Inline, error) {
	if tagPattern.MatchString(source) {
		return mathml.Inline{}, errors.New(`\tag only works in display maths`)
	}
	formula, err := refine(r.engine.TextStyle(treebloodDialect(source)))
	if err != nil {
		return mathml.Inline{}, err
	}
	return formula.Inline(), nil
}

func (r *Renderer) Display(source string) (mathml.Equation, error) {
	body, number, lastRow, err := extractNumber(source)
	if err != nil {
		return mathml.Equation{}, err
	}
	body = noNumberPattern.ReplaceAllString(body, "")
	formula, err := refine(r.engine.DisplayStyle(treebloodDialect(body)))
	if err != nil {
		return mathml.Equation{}, err
	}
	return formula.Equation(number, lastRow), nil
}

func extractNumber(source string) (body, number string, lastRow bool, err error) {
	tags := tagPattern.FindAllStringSubmatchIndex(source, -1)
	if len(tags) == 0 {
		return source, "", false, nil
	}
	if len(tags) > 1 {
		return "", "", false, errors.New(`an equation block can carry one \tag; split it into several blocks`)
	}
	tag := tags[0]
	rest := source[tag[1]:]
	return source[:tag[0]] + rest, source[tag[2]:tag[3]], strings.Contains(rest, `\end{align`), nil
}

// Treeblood reads \| as a single bar. The \\ pair keeps a line break before a bar intact.
var doubleBars = strings.NewReplacer(`\\`, `\\`, `\|`, `\Vert `)

func treebloodDialect(source string) string {
	return doubleBars.Replace(colourPattern.ReplaceAllString(source, `\textcolor$1`))
}

// Treeblood appends the source in <pre> tags, with a line below it that points at the mistake.
var excerptPattern = regexp.MustCompile(`(?s)<pre>(.*)\n[^\n]*\n</pre>`)

func plain(err error) error {
	message := err.Error()
	excerpt := excerptPattern.FindStringSubmatchIndex(message)
	if excerpt == nil {
		return err
	}
	return errors.New(message[:excerpt[0]] + ": " + strings.Join(strings.Fields(message[excerpt[2]:excerpt[3]]), " "))
}

func refine(markup string, err error) (*mathml.Node, error) {
	if err != nil {
		return nil, plain(err)
	}
	root, err := mathml.Parse(annotationPattern.ReplaceAllString(markup, ""))
	if err != nil {
		return nil, fmt.Errorf("the MathML does not parse: %w", err)
	}
	if err := root.Refine(); err != nil {
		return nil, err
	}
	return root, nil
}
