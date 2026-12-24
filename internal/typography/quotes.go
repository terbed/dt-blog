package typography

import (
	"regexp"
	"unicode"

	"github.com/yuin/goldmark/ast"
	"github.com/yuin/goldmark/parser"
	"github.com/yuin/goldmark/text"
)

var (
	singleQuoted = regexp.MustCompile(`^'\pL(?:[^'\n]|'\pL)*[^\s']'(?:\PL|$)`)
	contraction  = regexp.MustCompile(`^'(?:twas|tis|til|em|net|n)\b`)
)

// Goldmark reads any quote before e, l, n or t as an apostrophe, as in 'twas,
// which turns the opening quote of 'nests' the wrong way.
type openingQuoteParser struct{}

func (p *openingQuoteParser) Trigger() []byte { return []byte{'\''} }

func (p *openingQuoteParser) Parse(_ ast.Node, block text.Reader, _ parser.Context) ast.Node {
	before := block.PrecendingCharacter()
	line, _ := block.PeekLine()
	if unicode.IsLetter(before) || unicode.IsDigit(before) || contraction.Match(line) || !singleQuoted.Match(line) {
		return nil
	}
	block.Advance(1)
	quote := ast.NewString([]byte("&lsquo;"))
	quote.SetCode(true)
	return quote
}
