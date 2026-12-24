package pagination_test

import (
	"fmt"
	"testing"

	"terbe.dev/site/internal/pagination"
)

type line string

func (line) Height() float64 { return 1 }

func section(blocks ...[]line) pagination.Section[line] {
	return pagination.Section[line]{
		Above: []line{"space"}, Heading: []line{"Jobs"}, Continued: []line{"Jobs again"}, Between: []line{"gap"}, Blocks: blocks,
	}
}

func assertPages(t *testing.T, height float64, sections []pagination.Section[line], want [][]line) {
	t.Helper()
	if got := pagination.Paginate(height, sections); fmt.Sprintf("%q", got) != fmt.Sprintf("%q", want) {
		t.Errorf("got  %q\nwant %q", got, want)
	}
}

func TestABlockThatFitsStaysOnThePage(t *testing.T) {
	assertPages(t, 7, []pagination.Section[line]{section([]line{"a"}), section([]line{"b"}, []line{"c"})},
		[][]line{{"Jobs", "a", "space", "Jobs", "b", "gap", "c"}})
}

func TestABlockThatDoesNotFitMovesWholeUnderARepeatedHeading(t *testing.T) {
	assertPages(t, 5, []pagination.Section[line]{section([]line{"a", "a"}, []line{"b", "b"})},
		[][]line{{"Jobs", "a", "a"}, {"Jobs again", "b", "b"}})
}

func TestAHeadingTravelsWithItsFirstBlock(t *testing.T) {
	assertPages(t, 5, []pagination.Section[line]{section([]line{"a", "a"}), section([]line{"b"})},
		[][]line{{"Jobs", "a", "a"}, {"Jobs", "b"}})
}

func TestABlockTallerThanAPageRunsOn(t *testing.T) {
	assertPages(t, 3, []pagination.Section[line]{section([]line{"a", "b", "c", "d", "e"})},
		[][]line{{"Jobs", "a", "b"}, {"Jobs again", "c", "d"}, {"Jobs again", "e"}})
}
