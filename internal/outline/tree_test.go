package outline_test

import (
	"strings"
	"testing"

	"terbe.dev/site/internal/markdown"
	"terbe.dev/site/internal/outline"
)

func TestTreeDrawsSectionsAndSubsections(t *testing.T) {
	entries := outline.Tree([]markdown.Heading{
		{Level: 2, Text: "One"}, {Level: 3, Text: "One A"}, {Level: 4, Text: "Too deep"}, {Level: 3, Text: "One B"},
		{Level: 2, Text: "Two"}, {Level: 3, Text: "Two A"},
	})
	var lines []string
	for _, entry := range entries {
		lines = append(lines, entry.Branch+entry.Text)
	}
	want := `├── One
│   ├── One A
│   └── One B
└── Two
    └── Two A`
	if got := strings.Join(lines, "\n"); got != want {
		t.Errorf("got\n%s", got)
	}
}

func TestAWrappedHeadingKeepsItsBranchesConnected(t *testing.T) {
	entries := outline.Tree([]markdown.Heading{{Level: 2}, {Level: 3}, {Level: 2}})
	if !strings.HasPrefix(entries[0].Rail, "│   │\n") || !strings.HasPrefix(entries[1].Rail, "│       \n") {
		t.Errorf("got %q and %q", entries[0].Rail, entries[1].Rail)
	}
}

func TestSectionsCountsTopLevelHeadingsOnly(t *testing.T) {
	if got := outline.Sections([]markdown.Heading{{Level: 2}, {Level: 3}, {Level: 2}}); got != 2 {
		t.Errorf("got %d", got)
	}
}
