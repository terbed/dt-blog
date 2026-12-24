package typography_test

import "testing"

func TestSingleQuotesFaceTheirWord(t *testing.T) {
	assertSmartened(t, "that 'nests' them", "that ‘nests’ them")
	assertSmartened(t, "'twas the authors' own, don't", "’twas the authors’ own, don’t")
}
