package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"strconv"

	"terbe.dev/site/internal/blog"
)

const (
	succeeded = 0
	failed    = 1
	misused   = 2

	usage        = "usage: site build | dev | down | write | publish | new | cv | typst | lsp"
	newUsage     = `usage: just new "Post title" [project]`
	writeUsage   = `usage: just write "Post title" [project], or the slug or path of a post`
	publishUsage = "usage: just publish <slug>"
)

type DevOptions struct {
	Port     int
	Open     bool
	Attended bool
}

type Commands interface {
	Build(ctx context.Context) error
	Dev(ctx context.Context, options DevOptions) error
	Down(ctx context.Context, port int) (message string, err error)
	New(section blog.Section, title string) error
	Write(ctx context.Context, section blog.Section, wanted string) error
	Publish(ctx context.Context, slug string) error
	RefreshCV(ctx context.Context) error
	RefreshTypst(ctx context.Context) error
	ServeEditor(ctx context.Context) error
}

type Deps struct {
	Commands Commands
	Output   io.Writer
	Errors   io.Writer
}

type CLI struct {
	commands Commands
	output   io.Writer
	errors   io.Writer
}

func NewCLI(deps *Deps) *CLI {
	return &CLI{commands: deps.Commands, output: deps.Output, errors: deps.Errors}
}

type misuse struct{ error }

func (c *CLI) Run(ctx context.Context, arguments []string) (exitCode int) {
	err := c.dispatch(ctx, arguments)
	var wrong misuse
	switch {
	case err == nil, errors.Is(err, flag.ErrHelp):
		return succeeded
	case errors.As(err, &wrong):
		fmt.Fprintln(c.errors, wrong)
		return misused
	case errors.Is(err, context.Canceled):
		fmt.Fprintln(c.errors, "interrupted")
		return failed
	default:
		fmt.Fprintln(c.errors, err)
		return failed
	}
}

func (c *CLI) dispatch(ctx context.Context, arguments []string) error {
	if len(arguments) == 0 {
		return misuse{errors.New(usage)}
	}
	flags := flag.NewFlagSet(arguments[0], flag.ContinueOnError)
	switch arguments = arguments[1:]; flags.Name() {
	case "build":
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.commands.Build(ctx)
	case "dev":
		options := DevOptions{}
		port := portFlag(flags, "use exactly this `port`; otherwise the first free one from 8803")
		flags.BoolVar(&options.Open, "open", true, "open the browser")
		flags.BoolVar(&options.Attended, "attended", false, "stop when the last editor leaves")
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		options.Port = *port
		return c.commands.Dev(ctx, options)
	case "down":
		port := portFlag(flags, "stop the preview on this `port`; otherwise this folder's")
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.down(ctx, *port)
	case "new":
		section, title, err := c.parseSubject(flags, arguments, newUsage)
		if err != nil {
			return err
		}
		return c.commands.New(section, title)
	case "write":
		section, wanted, err := c.parseSubject(flags, arguments, writeUsage)
		if err != nil {
			return err
		}
		return c.commands.Write(ctx, section, wanted)
	case "publish":
		slug, err := c.parseOne(flags, arguments, publishUsage)
		if err != nil {
			return err
		}
		return c.commands.Publish(ctx, slug)
	case "cv":
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.commands.RefreshCV(ctx)
	case "typst":
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.commands.RefreshTypst(ctx)
	case "lsp":
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.commands.ServeEditor(ctx)
	default:
		return misuse{errors.New(usage)}
	}
}

func (c *CLI) down(ctx context.Context, port int) error {
	message, err := c.commands.Down(ctx, port)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintln(c.output, message)
	return err
}

// portFlag stays 0 without the flag, which leaves the choice to the command.
func portFlag(flags *flag.FlagSet, usage string) *int {
	port := new(int)
	flags.Func("port", usage, func(text string) error {
		number, err := strconv.ParseUint(text, 10, 16)
		if err != nil || number == 0 {
			return errors.New("a port is a number from 1 to 65535")
		}
		*port = int(number)
		return nil
	})
	return port
}

func (c *CLI) parse(flags *flag.FlagSet, arguments []string) error {
	if err := c.parseFlags(flags, arguments); err != nil {
		return err
	}
	if flags.NArg() > 0 {
		return misuse{fmt.Errorf("%s does not take %q", flags.Name(), flags.Arg(0))}
	}
	return nil
}

func (c *CLI) parseSubject(flags *flag.FlagSet, arguments []string, usage string) (section blog.Section, wanted string, err error) {
	kind := flags.String("kind", "post", "post or project")
	if wanted, err = c.parseOne(flags, arguments, usage); err != nil {
		return 0, "", err
	}
	section, err = sectionOf(*kind)
	return section, wanted, err
}

func (c *CLI) parseOne(flags *flag.FlagSet, arguments []string, usage string) (string, error) {
	if err := c.parseFlags(flags, arguments); err != nil {
		return "", err
	}
	if flags.NArg() != 1 {
		return "", misuse{errors.New(usage)}
	}
	return flags.Arg(0), nil
}

func (c *CLI) parseFlags(flags *flag.FlagSet, arguments []string) error {
	flags.SetOutput(io.Discard)
	err := flags.Parse(arguments)
	if errors.Is(err, flag.ErrHelp) {
		flags.SetOutput(c.errors)
		flags.Usage()
		return err
	}
	if err != nil {
		return misuse{fmt.Errorf("%s: %w", flags.Name(), err)}
	}
	return nil
}

func sectionOf(kind string) (blog.Section, error) {
	switch kind {
	case "post":
		return blog.Writing, nil
	case "project":
		return blog.Projects, nil
	default:
		return 0, misuse{fmt.Errorf("kind %q is not post or project; a title of several words needs quotes", kind)}
	}
}
