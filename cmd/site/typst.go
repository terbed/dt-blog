package main

import (
	"context"
	"fmt"
	"time"

	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/typst"
)

const (
	typstCache   = "typst-math.json"
	typstTimeout = 30 * time.Second
)

func newTypesetter(preview bool) *typst.Typesetter {
	return typst.NewTypesetter(&typst.TypesetterConfig{Preview: preview}, &typst.TypesetterDeps{
		Compiler: typst.NewCommand(&typst.CommandConfig{Binary: "typst", Timeout: typstTimeout}),
		Cache:    typst.NewCacheFile(&typst.CacheFileConfig{Path: typstCache}),
	})
}

func (site) RefreshTypst(ctx context.Context) error {
	loaded, err := newLoader().Load()
	if err != nil {
		return err
	}
	return newTypesetter(true).Refresh(ctx, generator.TypstFormulas(loaded.Library))
}

func printTypstNotice(ctx context.Context) error {
	notice, err := newTypesetter(true).VersionNotice(ctx)
	if notice != "" {
		fmt.Println(notice)
	}
	return err
}
