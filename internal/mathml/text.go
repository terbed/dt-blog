package mathml

import (
	"strings"
	"unicode"
	"unicode/utf8"
)

const (
	binaryOperators    = "+−±×⋅∪∩"
	invisibleOperators = "\u2061\u2062\u2063\u2064"
	brace              = "⏟"
)

var accents = map[string]string{hat: wideHat, wideHat: wideHat, bar: "\u0304"}

// linear writes a formula on one line, as it is typed in a search: y_t = αx_t.
func (n *Node) linear() string {
	return strings.Join(strings.Fields(n.line()), " ")
}

func (n *Node) line() string {
	switch n.Name {
	case "msub", "munder":
		if n.Children[1].plainText() == brace {
			return n.Children[0].line()
		}
		return n.Children[0].line() + "_" + n.Children[1].script()
	case "msup":
		if n.Children[1].isPrime() {
			return n.Children[0].line() + n.Children[1].Text
		}
		return n.Children[0].line() + "^" + n.Children[1].script()
	case "msubsup", "munderover":
		if n.Children[2].isPrime() {
			return n.Children[0].line() + n.Children[2].Text + "_" + n.Children[1].script()
		}
		return n.Children[0].line() + "_" + n.Children[1].script() + "^" + n.Children[2].script()
	case "mover":
		if accent, known := accents[n.Children[1].plainText()]; known {
			return n.Children[0].script() + accent
		}
		return n.Children[0].line() + "^" + n.Children[1].script()
	case "mfrac":
		return n.Children[0].group() + "/" + n.Children[1].group()
	case "msqrt":
		return "√" + (&Node{Name: "mrow", Children: n.Children}).group()
	case "mtable":
		return n.join("; ")
	case "mtr":
		return n.join(" ")
	case "mspace":
		return " "
	case "mo":
		return n.operator()
	default:
		if len(n.Children) == 0 {
			return plainLetters(n.Text)
		}
		return n.row()
	}
}

func (n *Node) row() string {
	var out strings.Builder
	for index, child := range n.Children {
		if child.isRelation() || index > 0 && child.isBinary() {
			out.WriteString(" " + child.Text + " ")
			continue
		}
		out.WriteString(child.line())
		if child.endsInScript() && index+1 < len(n.Children) && n.Children[index+1].Name != "mo" {
			out.WriteString(" ")
		}
	}
	return out.String()
}

func (n *Node) isBinary() bool {
	return n.Name == "mo" && n.Attributes["form"] != "prefix" && n.Text != "" && strings.Contains(binaryOperators, n.Text)
}

func (n *Node) endsInScript() bool {
	switch n.Name {
	case "msub", "msup", "msubsup", "munder", "munderover":
		return true
	case "mrow":
		return len(n.Children) > 0 && n.Children[len(n.Children)-1].endsInScript()
	default:
		return false
	}
}

func (n *Node) operator() string {
	first, size := utf8.DecodeRuneInString(n.Text)
	switch {
	case n.Text == "" || strings.Contains(invisibleOperators, n.Text):
		return ""
	case n.Text == ",":
		return ", "
	case size < len(n.Text) && unicode.IsLetter(first):
		return " " + n.Text + " "
	default:
		return n.Text
	}
}

func (n *Node) join(separator string) string {
	parts := make([]string, len(n.Children))
	for index, child := range n.Children {
		parts[index] = child.line()
	}
	return strings.Join(parts, separator)
}

func (n *Node) script() string { return strings.ReplaceAll(n.group(), " ", "") }

func (n *Node) group() string {
	text := n.linear()
	if strings.ContainsFunc(text, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsDigit(character) && !strings.ContainsRune(".′∞", character)
	}) {
		return "(" + text + ")"
	}
	return text
}

const (
	boldLatin, boldLatinDotlessI = 0x1D400, 0x1D6A4
	boldGreek, boldDigits        = 0x1D6A8, 0x1D7CE
	endOfAlphabets, endOfDigits  = 0x1D7CA, 0x1D800

	latin  = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz"
	greek  = "ΑΒΓΔΕΖΗΘΙΚΛΜΝΞΟΠΡΘΣΤΥΦΧΨΩ∇αβγδεζηθικλμνξοπρςστυφχψω∂ϵϑϰϕϱϖ"
	digits = "0123456789"
)

// Unicode has a second set of letters for italic, bold and script maths, which
// nobody types into a search. Each alphabet follows the last without a gap.
func plainLetters(text string) string {
	return strings.Map(func(character rune) rune {
		switch {
		case character == 'ℎ':
			return 'h'
		case character >= boldLatin && character < boldLatinDotlessI:
			return letterOf(latin, character-boldLatin)
		case character >= boldGreek && character < endOfAlphabets:
			return letterOf(greek, character-boldGreek)
		case character >= boldDigits && character < endOfDigits:
			return letterOf(digits, character-boldDigits)
		default:
			return character
		}
	}, text)
}

func letterOf(alphabet string, offset rune) rune {
	letters := []rune(alphabet)
	return letters[int(offset)%len(letters)]
}
