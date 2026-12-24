package browser

import (
	"log/slog"
	"os/exec"
)

type OpenerConfig struct {
	Command string
}

type OpenerDeps struct {
	Log *slog.Logger
}

type Opener struct {
	command string
	log     *slog.Logger
}

func NewOpener(cfg *OpenerConfig, deps *OpenerDeps) *Opener {
	return &Opener{command: cfg.Command, log: deps.Log}
}

// Open neither waits for the command nor stops it later: xdg-open can stay and be the browser itself.
func (o *Opener) Open(url string) error {
	process := exec.Command(o.command, url)
	if err := process.Start(); err != nil {
		return err
	}
	go func() {
		if err := process.Wait(); err != nil {
			o.log.Warn("the browser did not open", "url", url, "command", o.command, "error", err)
		}
	}()
	return nil
}
