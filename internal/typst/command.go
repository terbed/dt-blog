package typst

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"strings"
	"time"
)

const outputPatience = time.Second

type CommandConfig struct {
	Binary  string
	Timeout time.Duration
}

type Command struct {
	binary  string
	timeout time.Duration
}

func NewCommand(cfg *CommandConfig) *Command {
	return &Command{binary: cfg.Binary, timeout: cfg.Timeout}
}

func (c *Command) Version(ctx context.Context) (string, error) {
	output, _, err := c.run(ctx, "", "--version")
	if err != nil {
		return "", err
	}
	fields := strings.Fields(output)
	if len(fields) < 2 {
		return "", fmt.Errorf("%s --version printed %q", c.binary, output)
	}
	return fields[1], nil
}

func (c *Command) Compile(ctx context.Context, document string) (page, diagnostics string, err error) {
	return c.run(ctx, document, "compile", "--features", "html", "--format", "html", "-", "-")
}

func (c *Command) run(ctx context.Context, input string, arguments ...string) (output, diagnostics string, err error) {
	limited, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	var printed, complaints bytes.Buffer
	process := exec.CommandContext(limited, c.binary, arguments...)
	process.Stdin = strings.NewReader(input)
	process.Stdout, process.Stderr = &printed, &complaints
	process.WaitDelay = outputPatience
	err = process.Run()
	if errors.Is(err, exec.ErrNotFound) {
		err = fmt.Errorf("the %s command is not installed; install it, or run just typst on a machine that has it", c.binary)
	} else if ctx.Err() != nil {
		err = ctx.Err()
	} else if limited.Err() != nil {
		err = fmt.Errorf("%s did not finish within %s", c.binary, c.timeout)
	} else if err != nil {
		err = fmt.Errorf("%s: %w", c.binary, err)
	}
	return printed.String(), complaints.String(), err
}
