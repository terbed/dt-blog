package processes

import (
	"context"
	"os/exec"
	"strconv"
	"strings"
	"time"

	"terbe.dev/site/internal/control"
)

const longestCommand = 60

type LookupConfig struct {
	Lsof    string
	Ps      string
	Timeout time.Duration
}

type Lookup struct {
	cfg LookupConfig
}

func NewLookup(cfg *LookupConfig) *Lookup { return &Lookup{cfg: *cfg} }

func (l *Lookup) Listening(ctx context.Context, port int) (process control.Process, known bool) {
	ctx, cancel := context.WithTimeout(ctx, l.cfg.Timeout)
	defer cancel()
	id := field('p', output(ctx, l.cfg.Lsof, "-nP", "-iTCP:"+strconv.Itoa(port), "-sTCP:LISTEN", "-Fp"))
	pid, err := strconv.Atoi(id)
	if err != nil {
		return control.Process{}, false
	}
	command := []rune(strings.TrimSpace(output(ctx, l.cfg.Ps, "-o", "command=", "-p", id)))
	if len(command) > longestCommand {
		command = append(command[:longestCommand], '…')
	}
	folder := field('n', output(ctx, l.cfg.Lsof, "-a", "-p", id, "-d", "cwd", "-Fn"))
	return control.Process{PID: pid, Command: string(command), Folder: folder}, true
}

// output is empty when the command fails: the answer only makes a message better.
func output(ctx context.Context, command string, arguments ...string) string {
	printed, err := exec.CommandContext(ctx, command, arguments...).Output()
	if err != nil {
		return ""
	}
	return string(printed)
}

func field(kind byte, printed string) string {
	for line := range strings.Lines(printed) {
		if line[0] == kind {
			return strings.TrimSpace(line[1:])
		}
	}
	return ""
}
