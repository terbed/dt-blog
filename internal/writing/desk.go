package writing

import (
	"context"
	"fmt"
	"io"
	"io/fs"
	"path"
	"strings"

	"terbe.dev/site/internal/blog"
)

type Drafts interface {
	File(section blog.Section, title string) (file string, err error)
	Draft(section blog.Section, title string) (file string, err error)
}

type DeskConfig struct {
	Root   string
	Editor string
}

type DeskDeps struct {
	Files       fs.FS
	Drafts      Drafts
	Locate      func(ctx context.Context) (address string, err error)
	AwaitPage   func(ctx context.Context, url string)
	OpenBrowser func(url string) error
	Edit        func(editor, file string) error
	Output      io.Writer
}

type Desk struct {
	cfg  DeskConfig
	deps DeskDeps
}

func NewDesk(cfg *DeskConfig, deps *DeskDeps) *Desk { return &Desk{cfg: *cfg, deps: *deps} }

func (d *Desk) Write(ctx context.Context, section blog.Section, wanted string) error {
	post, news, err := d.choose(section, wanted)
	if err != nil {
		return err
	}
	if d.cfg.Editor == "" {
		news = post.Source.File + " is ready; $VISUAL and $EDITOR are not set, so open it in your editor"
	}
	fmt.Fprintln(d.deps.Output, news)
	address, err := d.deps.Locate(ctx)
	if err != nil {
		return err
	}
	page := address + post.Path()
	fmt.Fprintln(d.deps.Output, "preview at "+page+"; just down stops it")
	d.deps.AwaitPage(ctx, page)
	if ctx.Err() != nil {
		return ctx.Err()
	}
	if err := d.deps.OpenBrowser(page); err != nil {
		fmt.Fprintf(d.deps.Output, "the browser did not open (%v); open that address yourself\n", err)
	}
	if d.cfg.Editor == "" {
		return nil
	}
	return d.deps.Edit(d.cfg.Editor, post.Source.File)
}

func (d *Desk) choose(section blog.Section, wanted string) (post blog.Post, news string, err error) {
	if post, found := d.existing(section, wanted); found {
		return post, "opening " + post.Source.File, nil
	}
	file, err := d.deps.Drafts.File(section, wanted)
	if err != nil {
		return blog.Post{}, "", err
	}
	if post, found := d.at(section, file); found {
		return post, file + " already exists, so this opens it", nil
	}
	if file, err = d.deps.Drafts.Draft(section, wanted); err != nil {
		return blog.Post{}, "", err
	}
	return postOf(section, file), "new draft " + file, nil
}

func (d *Desk) existing(section blog.Section, wanted string) (post blog.Post, found bool) {
	other := blog.Projects
	if section == blog.Projects {
		other = blog.Writing
	}
	file := path.Clean(strings.TrimPrefix(wanted, d.cfg.Root+"/"))
	for _, section := range []blog.Section{section, other} {
		if post, found := d.at(section, folderOf(section)+"/"+wanted+".md"); found {
			return post, true
		}
		if post, found := d.at(section, file); found {
			return post, true
		}
	}
	return blog.Post{}, false
}

// at compares names itself, because a Mac's disk would also find Kit.md as kit.md.
func (d *Desk) at(section blog.Section, file string) (post blog.Post, found bool) {
	entries, err := fs.ReadDir(d.deps.Files, folderOf(section))
	if err != nil {
		return blog.Post{}, false
	}
	for _, entry := range entries {
		if folderOf(section)+"/"+entry.Name() == file && !entry.IsDir() && path.Ext(file) == ".md" {
			return postOf(section, file), true
		}
	}
	return blog.Post{}, false
}

func folderOf(section blog.Section) string { return "content/" + section.Folder() }

func postOf(section blog.Section, file string) blog.Post {
	return blog.Post{Section: section, Slug: strings.TrimSuffix(path.Base(file), ".md"), Source: blog.Source{File: file}}
}
