package highlight

import (
	"fmt"
	"html"
	"strings"

	"github.com/alecthomas/chroma/v2"
	"github.com/alecthomas/chroma/v2/lexers"
)

type LineRange struct {
	First int
	Last  int
}

func (r LineRange) contains(line int) bool { return r.First <= line && line <= r.Last }

type Highlighter struct{}

func NewHighlighter() *Highlighter { return &Highlighter{} }

func (h *Highlighter) Highlight(language, source string, marked []LineRange) (string, error) {
	lines, err := tokenize(language, source)
	if err != nil {
		return "", err
	}
	var out strings.Builder
	for index, line := range lines {
		if isMarked(marked, index+1) {
			out.WriteString("<mark>")
			writeTokens(&out, line)
			out.WriteString("</mark>")
			continue
		}
		writeTokens(&out, line)
	}
	return out.String(), nil
}

func tokenize(language, source string) ([][]chroma.Token, error) {
	if language == "" {
		return chroma.SplitTokensIntoLines([]chroma.Token{{Type: chroma.Text, Value: source}}), nil
	}
	lexer := lexers.Get(language)
	if lexer == nil {
		return nil, fmt.Errorf("unknown code language %q", language)
	}
	tokens, err := chroma.Tokenise(chroma.Coalesce(lexer), nil, source)
	if err != nil {
		return nil, err
	}
	return chroma.SplitTokensIntoLines(tokens), nil
}

func isMarked(marked []LineRange, line int) bool {
	for _, lines := range marked {
		if lines.contains(line) {
			return true
		}
	}
	return false
}

func writeTokens(out *strings.Builder, tokens []chroma.Token) {
	for _, token := range tokens {
		text := html.EscapeString(token.Value)
		class := classOf(token.Type)
		if class == "" || strings.TrimSpace(token.Value) == "" {
			out.WriteString(text)
			continue
		}
		body, ending := strings.CutSuffix(text, "\n")
		out.WriteString(`<span class="` + class + `">` + body + `</span>`)
		if ending {
			out.WriteString("\n")
		}
	}
}

func classOf(token chroma.TokenType) string {
	switch {
	case token.InCategory(chroma.Comment):
		return "c"
	case token.InCategory(chroma.Keyword), token == chroma.OperatorWord:
		return "k"
	case token == chroma.NameFunction, token == chroma.NameClass:
		return "d"
	case token.InSubCategory(chroma.LiteralString):
		return "s"
	default:
		return ""
	}
}
