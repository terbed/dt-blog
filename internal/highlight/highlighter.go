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
	if strings.HasPrefix(lexer.Config().Name, "Python") {
		documentPython(tokens)
	}
	return chroma.SplitTokensIntoLines(tokens), nil
}

// Chroma reads a Python docstring as any other string: one in triple quotes that opens its line is documentation.
func documentPython(tokens []chroma.Token) {
	opensLine := true
	for index, token := range tokens {
		if opensLine && token.Type.InSubCategory(chroma.LiteralString) && (strings.HasPrefix(token.Value, `"""`) || strings.HasPrefix(token.Value, "'''")) {
			tokens[index].Type = chroma.LiteralStringDoc
		}
		if text := strings.TrimRight(token.Value, " \t"); text != "" {
			opensLine = strings.HasSuffix(text, "\n")
		}
	}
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
	case token == chroma.CommentPreproc, token == chroma.CommentPreprocFile, token == chroma.NameDecorator, token == chroma.NameAttribute, token == chroma.NameTag:
		return "a"
	case token.InCategory(chroma.Comment), token == chroma.LiteralStringDoc:
		return "c"
	case token == chroma.KeywordType, token == chroma.NameBuiltin, token == chroma.NameBuiltinPseudo:
		return "b"
	case token == chroma.KeywordConstant, token.InSubCategory(chroma.LiteralNumber):
		return "n"
	case token.InCategory(chroma.Keyword), token == chroma.OperatorWord:
		return "k"
	case token == chroma.NameFunction, token == chroma.NameClass:
		return "d"
	case token == chroma.LiteralStringEscape, token == chroma.LiteralStringInterpol:
		return ""
	case token.InSubCategory(chroma.LiteralString):
		return "s"
	case token == chroma.NameVariable, token == chroma.NameConstant:
		return "v"
	default:
		return ""
	}
}
