package cli

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"

	"terbe.dev/site/internal/blog"
)

const (
	succeeded = 0
	failed    = 1
	misused   = 2

	usage    = "usage: site build | dev | new | cv | typst | lsp"
	newUsage = `usage: just new "Post title" [project]`
)

type DevOptions struct {
	Port     int
	Open     bool
	Attended bool
}

type Commands interface {
	Build(ctx context.Context) error
	Dev(ctx context.Context, options DevOptions) error
	New(section blog.Section, title string) error
	RefreshCV(ctx context.Context) error
	RefreshTypst(ctx context.Context) error
	ServeEditor(ctx context.Context, port int) error
}

type Config struct {
	DefaultPort int
}

type Deps struct {
	Commands Commands
	Errors   io.Writer
}

type CLI struct {
	defaultPort int
	commands    Commands
	errors      io.Writer
}

func NewCLI(cfg *Config, deps *Deps) *CLI {
	return &CLI{defaultPort: cfg.DefaultPort, commands: deps.Commands, errors: deps.Errors}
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
		flags.IntVar(&options.Port, "port", c.defaultPort, "port on 127.0.0.1")
		flags.BoolVar(&options.Open, "open", true, "open the browser")
		flags.BoolVar(&options.Attended, "attended", false, "stop when the last editor leaves")
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.commands.Dev(ctx, options)
	case "new":
		kind := flags.String("kind", "post", "post or project")
		title, err := c.parseTitle(flags, arguments)
		if err != nil {
			return err
		}
		section, err := sectionOf(*kind)
		if err != nil {
			return err
		}
		return c.commands.New(section, title)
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
		port := flags.Int("port", c.defaultPort, "port of the preview")
		if err := c.parse(flags, arguments); err != nil {
			return err
		}
		return c.commands.ServeEditor(ctx, *port)
	default:
		return misuse{errors.New(usage)}
	}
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

func (c *CLI) parseTitle(flags *flag.FlagSet, arguments []string) (string, error) {
	if err := c.parseFlags(flags, arguments); err != nil {
		return "", err
	}
	if flags.NArg() != 1 {
		return "", misuse{errors.New(newUsage)}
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
		return 0, misuse{fmt.Errorf("kind %q is not post or project", kind)}
	}
}
