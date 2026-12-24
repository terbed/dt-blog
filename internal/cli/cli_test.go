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
	called  string
	message string
	err     error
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
func (r *recorder) Write(_ context.Context, section blog.Section, wanted string) error {
	return r.record("write %s %q", section.Name(), wanted)
}
func (r *recorder) Publish(_ context.Context, slug string) error { return r.record("publish %q", slug) }
func (r *recorder) ServeEditor(context.Context) error            { return r.record("lsp") }

func (r *recorder) Down(_ context.Context, port int) (message string, err error) {
	return r.message, r.record("down %d", port)
}

func down(t *testing.T, commands *recorder, arguments ...string) (printed, complained string, exitCode int) {
	t.Helper()
	var out, complaints bytes.Buffer
	exitCode = cli.NewCLI(&cli.Deps{Commands: commands, Output: &out, Errors: &complaints}).Run(t.Context(), append([]string{"down"}, arguments...))
	return out.String(), complaints.String(), exitCode
}

func run(t *testing.T, failure error, arguments ...string) (called, printed string, exitCode int) {
	t.Helper()
	commands := &recorder{err: failure}
	var out bytes.Buffer
	exitCode = cli.NewCLI(&cli.Deps{Commands: commands, Errors: &out}).Run(t.Context(), arguments)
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
	t.Run("dev", func(t *testing.T) { assertRuns(t, "dev {Port:0 Open:true Attended:false}", "dev") })
	t.Run("dev with every flag", func(t *testing.T) {
		assertRuns(t, "dev {Port:9000 Open:false Attended:true}", "dev", "-port", "9000", "-open=false", "-attended")
	})
	t.Run("lsp", func(t *testing.T) { assertRuns(t, "lsp", "lsp") })
	t.Run("new", func(t *testing.T) { assertRuns(t, `new writing "On -x"`, "new", "--", "On -x") })
	t.Run("write", func(t *testing.T) { assertRuns(t, `write writing "On -x"`, "write", "--", "On -x") })
	t.Run("write a project", func(t *testing.T) { assertRuns(t, `write projects "Tool"`, "write", "-kind", "project", "Tool") })
	t.Run("publish", func(t *testing.T) { assertRuns(t, `publish "on-x"`, "publish", "--", "on-x") })
	t.Run("new project", func(t *testing.T) { assertRuns(t, `new projects "Tool"`, "new", "-kind", "project", "Tool") })
}

func TestDownSaysWhatHappened(t *testing.T) {
	t.Run("on standard output", func(t *testing.T) {
		printed, complained, exitCode := down(t, &recorder{message: "stopped"})
		if printed != "stopped\n" || complained != "" || exitCode != 0 {
			t.Errorf("printed %q and %q, exit %d", printed, complained, exitCode)
		}
	})
	t.Run("on standard error when it failed", func(t *testing.T) {
		printed, complained, exitCode := down(t, &recorder{err: errors.New("held by pid 42")})
		if printed != "" || complained != "held by pid 42\n" || exitCode != 1 {
			t.Errorf("printed %q and %q, exit %d", printed, complained, exitCode)
		}
	})
	t.Run("for the port it was given", func(t *testing.T) {
		commands := &recorder{}
		if down(t, commands, "-port", "8804"); commands.called != "down 8804" {
			t.Errorf("ran %q", commands.called)
		}
	})
}

func TestMisuseRunsNothing(t *testing.T) {
	t.Run("without a command", func(t *testing.T) { assertMisuse(t, "usage: site build") })
	t.Run("with an unknown command", func(t *testing.T) { assertMisuse(t, "usage: site build", "deploy") })
	t.Run("with an unknown flag", func(t *testing.T) { assertMisuse(t, "build: flag provided but not defined: -draft", "build", "-draft") })
	t.Run("with a port that is no number", func(t *testing.T) { assertMisuse(t, "a port is a number from 1 to 65535", "dev", "-port", "high") })
	t.Run("with an argument too many", func(t *testing.T) { assertMisuse(t, `dev does not take "8804"`, "dev", "8804") })
	t.Run("without a title", func(t *testing.T) { assertMisuse(t, "usage: just new", "new") })
	t.Run("without anything to write", func(t *testing.T) { assertMisuse(t, "usage: just write", "write") })
	t.Run("without a slug", func(t *testing.T) { assertMisuse(t, "usage: just publish <slug>", "publish") })
	t.Run("with a title that lost its quotes", func(t *testing.T) {
		assertMisuse(t, `kind "title" is not post or project; a title of several words needs quotes`, "write", "-kind", "title", "My")
	})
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
