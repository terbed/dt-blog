package main

import (
	"context"
	"os"
	"time"

	"terbe.dev/site/internal/gate"
	"terbe.dev/site/internal/output"
	"terbe.dev/site/internal/publishing"
)

const checkPatience = time.Second

func (commands site) Publish(ctx context.Context, slug string) error {
	return publishing.NewPublisher(&publishing.PublisherConfig{TypstCache: typstCache}, &publishing.PublisherDeps{
		Loader:       newLoader(),
		Files:        os.DirFS("."),
		Target:       output.NewDirectory(&output.DirectoryConfig{Path: "."}),
		Now:          time.Now,
		RefreshTypst: commands.RefreshTypst,
		Check:        gate.NewGate(&gate.GateConfig{Command: []string{"just", "check"}, Patience: checkPatience}).Check,
		Output:       os.Stdout,
	}).Publish(ctx, slug)
}
