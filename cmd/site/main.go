package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/cli"
	"terbe.dev/site/internal/content"
	"terbe.dev/site/internal/cvarchive"
	"terbe.dev/site/internal/cvpdf"
	"terbe.dev/site/internal/cvtext"
	"terbe.dev/site/internal/generator"
	"terbe.dev/site/internal/highlight"
	"terbe.dev/site/internal/latex"
	"terbe.dev/site/internal/output"
	"terbe.dev/site/internal/scaffold"
)

const (
	textColumns    = 78
	contentFolder  = "content"
	templateFolder = "templates"
	assetFolder    = "assets"
	staticFolder   = "static"
	outputFolder   = "dist"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM, syscall.SIGHUP)
	context.AfterFunc(ctx, stop)
	os.Exit(cli.NewCLI(&cli.Deps{Commands: site{}, Output: os.Stdout, Errors: os.Stderr}).Run(ctx, os.Args[1:]))
}

type site struct{}

func (site) Build(ctx context.Context) error {
	built, err := newGenerator(&generator.Config{}, newArchive()).Generate(ctx)
	if err != nil {
		return err
	}
	if err := output.NewDirectory(&output.DirectoryConfig{Path: outputFolder}).Replace(ctx, built.Files); err != nil {
		return err
	}
	fmt.Printf("%d posts, %d files → %s/\n", built.Published, len(built.Files), outputFolder)
	return nil
}

func (site) RefreshCV(ctx context.Context) error {
	loaded, err := newLoader().Load()
	if err := errors.Join(err, ctx.Err()); err != nil {
		return err
	}
	return newArchive().Refresh(generator.PrintedCV(loaded))
}

func (site) New(section blog.Section, title string) error {
	file, err := newScaffold().Draft(section, title)
	if err != nil {
		return err
	}
	fmt.Println(file)
	return nil
}

func newScaffold() *scaffold.Scaffold {
	return scaffold.New(&scaffold.Deps{Output: output.NewDirectory(&output.DirectoryConfig{Path: "."}), Site: newLoader().Site, Now: time.Now})
}

func newLoader() *content.Loader {
	return content.NewLoader(&content.LoaderDeps{Files: os.DirFS(contentFolder)})
}

func newArchive() *cvarchive.Archive {
	return cvarchive.New(&cvarchive.Deps{
		Files:    os.DirFS(staticFolder),
		Output:   output.NewDirectory(&output.DirectoryConfig{Path: staticFolder}),
		Renderer: cvpdf.NewRenderer(),
	})
}

func newGenerator(cfg *generator.Config, document generator.CVDocument) *generator.Generator {
	return generator.New(cfg, &generator.Deps{
		Loader:     newLoader(),
		Media:      os.DirFS(contentFolder + "/media"),
		Templates:  os.DirFS(templateFolder),
		Assets:     os.DirFS(assetFolder),
		Math:       latex.NewRenderer(),
		Typesetter: newTypesetter(cfg.Preview),
		Code:       highlight.NewHighlighter(),
		CVDocument: document,
		CVText:     cvtext.NewWriter(&cvtext.WriterConfig{Columns: textColumns}),
		Now:        time.Now,
	})
}
