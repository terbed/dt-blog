package cli_test

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"strings"
	"testing"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/cli"
)

type recorder struct {
	called string
	err    error
}

func (r *recorder) record(format string, arguments ...any) error {
	r.called += fmt.Sprintf(format, arguments...)
	return r.err
}

func (r *recorder) Build(context.Context) error        { return r.record("build") }
func (r *recorder) RefreshCV(context.Context) error    { return r.record("cv") }
func (r *recorder) RefreshTypst(context.Context) error { return r.record("typst") }
func (r *recorder) Dev(_ context.Context, options cli.DevOptions) error {
	return r.record("dev %+v", options)
}
func (r *recorder) New(section blog.Section, title string) error {
	return r.record("new %s %q", section.Name(), title)
}
func (r *recorder) ServeEditor(_ context.Context, port int) error { return r.record("lsp %d", port) }

func run(t *testing.T, failure error, arguments ...string) (called, printed string, exitCode int) {
	t.Helper()
	commands := &recorder{err: failure}
	var out bytes.Buffer
	exitCode = cli.NewCLI(&cli.Config{DefaultPort: 8803}, &cli.Deps{Commands: commands, Errors: &out}).Run(t.Context(), arguments)
	return commands.called, out.String(), exitCode
}

func assertRuns(t *testing.T, want string, arguments ...string) {
	t.Helper()
	called, printed, exitCode := run(t, nil, arguments...)
	if called != want || printed != "" || exitCode != 0 {
		t.Errorf("ran %q, printed %q, exit %d", called, printed, exitCode)
	}
}

func assertMisuse(t *testing.T, want string, arguments ...string) {
	t.Helper()
	called, printed, exitCode := run(t, nil, arguments...)
	if called != "" || !strings.Contains(printed, want) || exitCode != 2 {
		t.Errorf("ran %q, printed %q, exit %d", called, printed, exitCode)
	}
}

func TestEveryCommandRuns(t *testing.T) {
	t.Run("build", func(t *testing.T) { assertRuns(t, "build", "build") })
	t.Run("cv", func(t *testing.T) { assertRuns(t, "cv", "cv") })
	t.Run("typst", func(t *testing.T) { assertRuns(t, "typst", "typst") })
	t.Run("dev", func(t *testing.T) { assertRuns(t, "dev {Port:8803 Open:true Attended:false}", "dev") })
	t.Run("dev with every flag", func(t *testing.T) {
		assertRuns(t, "dev {Port:9000 Open:false Attended:true}", "dev", "-port", "9000", "-open=false", "-attended")
	})
	t.Run("lsp", func(t *testing.T) { assertRuns(t, "lsp 8803", "lsp") })
	t.Run("lsp on another port", func(t *testing.T) { assertRuns(t, "lsp 9000", "lsp", "-port", "9000") })
	t.Run("new", func(t *testing.T) { assertRuns(t, `new writing "On -x"`, "new", "--", "On -x") })
	t.Run("new project", func(t *testing.T) { assertRuns(t, `new projects "Tool"`, "new", "-kind", "project", "Tool") })
}

func TestMisuseRunsNothing(t *testing.T) {
	t.Run("without a command", func(t *testing.T) { assertMisuse(t, "usage: site build") })
	t.Run("with an unknown command", func(t *testing.T) { assertMisuse(t, "usage: site build", "deploy") })
	t.Run("with an unknown flag", func(t *testing.T) { assertMisuse(t, "build: flag provided but not defined: -draft", "build", "-draft") })
	t.Run("with a port that is no number", func(t *testing.T) { assertMisuse(t, "dev: invalid value", "dev", "-port", "high") })
	t.Run("with an argument too many", func(t *testing.T) { assertMisuse(t, `dev does not take "8804"`, "dev", "8804") })
	t.Run("without a title", func(t *testing.T) { assertMisuse(t, "usage: just new", "new") })
	t.Run("with an unknown kind", func(t *testing.T) {
		assertMisuse(t, `kind "page" is not post or project`, "new", "-kind", "page", "Title")
	})
}

func TestFailureIsPrintedOnce(t *testing.T) {
	if _, printed, exitCode := run(t, errors.New("a.md:3: bad date"), "build"); printed != "a.md:3: bad date\n" || exitCode != 1 {
		t.Errorf("printed %q, exit %d", printed, exitCode)
	}
}

func TestAnInterruptedCommandFails(t *testing.T) {
	if _, printed, exitCode := run(t, fmt.Errorf("typst: %w", context.Canceled), "build"); printed != "interrupted\n" || exitCode != 1 {
		t.Errorf("printed %q, exit %d", printed, exitCode)
	}
}

func TestHelpIsNotAFailure(t *testing.T) {
	if called, printed, exitCode := run(t, nil, "dev", "-h"); called != "" || !strings.Contains(printed, "stop when the last editor leaves") || exitCode != 0 {
		t.Errorf("ran %q, printed %q, exit %d", called, printed, exitCode)
	}
}
