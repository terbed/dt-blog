package gate

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"slices"
	"strings"
	"time"
)

type GateConfig struct {
	Command  []string
	Patience time.Duration
}

type Gate struct {
	command  []string
	patience time.Duration
}

func NewGate(cfg *GateConfig) *Gate { return &Gate{command: cfg.Command, patience: cfg.Patience} }

var (
	mistakePattern = regexp.MustCompile(`content/[^\s:]+:\d+: .+`)
	passedPattern  = regexp.MustCompile(`(?m)^(?:ok  |\?   )\t.*\n?`)
)

func (g *Gate) Check(ctx context.Context) error {
	var output bytes.Buffer
	command := exec.CommandContext(ctx, g.command[0], g.command[1:]...)
	command.Stdout, command.Stderr, command.WaitDelay = &output, &output, g.patience
	err := command.Run()
	switch {
	case err == nil:
		return nil
	case ctx.Err() != nil:
		return ctx.Err()
	case errors.Is(err, exec.ErrNotFound):
		return fmt.Errorf("%s is not installed or not on the PATH", g.command[0])
	}
	var mistakes []string
	for _, mistake := range mistakePattern.FindAllString(output.String(), -1) {
		if !slices.Contains(mistakes, mistake) {
			mistakes = append(mistakes, mistake)
		}
	}
	if len(mistakes) > 0 {
		return errors.New(strings.Join(mistakes, "\n"))
	}
	return errors.New("just check failed\n" + strings.TrimSpace(passedPattern.ReplaceAllString(output.String(), "")))
}
