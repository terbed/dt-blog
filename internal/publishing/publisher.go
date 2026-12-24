package publishing

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strconv"
	"strings"
	"time"

	"terbe.dev/site/internal/blog"
	"terbe.dev/site/internal/content"
)

type Loader interface {
	Load() (content.Content, error)
}

type Target interface {
	Write(name string, data []byte) error
}

type PublisherConfig struct {
	TypstCache string
}

type PublisherDeps struct {
	Loader       Loader
	Files        fs.FS
	Target       Target
	Now          func() time.Time
	RefreshTypst func(ctx context.Context) error
	Check        func(ctx context.Context) error
	Output       io.Writer
}

type Publisher struct {
	cfg  PublisherConfig
	deps PublisherDeps
}

func NewPublisher(cfg *PublisherConfig, deps *PublisherDeps) *Publisher {
	return &Publisher{cfg: *cfg, deps: *deps}
}

func (p *Publisher) Publish(ctx context.Context, slug string) error {
	loaded, err := p.deps.Loader.Load()
	if err != nil {
		return err
	}
	post, err := choose(loaded.Library.Posts, slug)
	if err != nil {
		return err
	}
	if !post.Draft {
		_, err := fmt.Fprintf(p.deps.Output, "%s is already published, dated %s; nothing changed\n", slug, post.Published)
		return err
	}
	file := post.Source.File
	draft, err := fs.ReadFile(p.deps.Files, file)
	if err != nil {
		return err
	}
	if strings.HasPrefix(post.Summary, blog.SummaryPlaceholder) {
		return fmt.Errorf("%s:%d: write the summary, then publish again", file, content.SummaryLine(draft))
	}
	today := loaded.Site.Today(p.deps.Now())
	published, err := content.Publish(file, draft, today)
	if err != nil {
		return err
	}
	formulas, err := p.formulas()
	if err != nil {
		return err
	}
	fmt.Fprintf(p.deps.Output, "checking %s with just check\n", file)
	if err := p.deps.Target.Write(file, published.Text); err != nil {
		return errors.Join(err, p.deps.Target.Write(file, draft))
	}
	if err := p.approve(ctx, post); err != nil {
		if ctx.Err() != nil {
			err = errors.New("interrupted")
		}
		return p.withdraw(post, draft, formulas, published, err)
	}
	next, err := p.next(post, formulas)
	if err != nil {
		return err
	}
	_, err = fmt.Fprintf(p.deps.Output, "%s is ready to go live: draft: true is gone and the date is %s\n%s\n", file, today, next)
	return err
}

func (p *Publisher) next(post blog.Post, formulas []byte) (string, error) {
	media := content.Folder + "/media/" + post.Slug
	figures, err := fs.ReadDir(p.deps.Files, media)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return "", err
	}
	refreshed, err := p.formulas()
	if err != nil {
		return "", err
	}
	var others []string
	if len(figures) > 0 {
		others = append(others, media+"/")
	}
	if !bytes.Equal(refreshed, formulas) {
		others = append(others, p.cfg.TypstCache)
	}
	if len(others) == 0 {
		return "next: commit " + post.Source.File + ", then push to main, which deploys it", nil
	}
	last := len(others) - 1
	changed := strings.Join(append([]string{post.Source.File}, others[:last]...), ", ") + " and " + others[last]
	return "next: commit " + changed + ", then push to main, which deploys them", nil
}

func choose(posts []blog.Post, slug string) (blog.Post, error) {
	var drafts []string
	var published *blog.Post
	for _, post := range posts {
		switch {
		case post.Slug == slug && post.Draft:
			return post, nil
		case post.Slug == slug:
			published = &post
		case post.Draft:
			drafts = append(drafts, post.Slug)
		}
	}
	switch {
	case published != nil:
		return *published, nil
	case len(drafts) == 0:
		return blog.Post{}, fmt.Errorf(`no post or project has the slug %q, and there are no drafts; just write "Title" starts one`, slug)
	default:
		return blog.Post{}, fmt.Errorf("no post or project has the slug %q; the drafts are: %s", slug, strings.Join(drafts, ", "))
	}
}

func (p *Publisher) approve(ctx context.Context, post blog.Post) error {
	if post.Source.Notation == blog.Typst {
		if err := p.deps.RefreshTypst(ctx); err != nil {
			return err
		}
	}
	return p.deps.Check(ctx)
}

func (p *Publisher) withdraw(post blog.Post, draft, formulas []byte, published content.Publication, cause error) error {
	file := post.Source.File
	current, err := fs.ReadFile(p.deps.Files, file)
	if err != nil {
		return errors.Join(cause, err)
	}
	if !bytes.Equal(current, published.Text) {
		return fmt.Errorf("%s was edited during the check, so it was not put back; add draft: true to it again: %w", file, cause)
	}
	if err := errors.Join(p.deps.Target.Write(file, draft), p.restoreFormulas(formulas)); err != nil {
		return errors.Join(cause, err)
	}
	return fmt.Errorf("%s is not published and its file is as it was: %s", post.Slug, inDraft(cause.Error(), file, published.RemovedLine))
}

func (p *Publisher) formulas() ([]byte, error) {
	data, err := fs.ReadFile(p.deps.Files, p.cfg.TypstCache)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	return data, err
}

func (p *Publisher) restoreFormulas(before []byte) error {
	current, err := p.formulas()
	if err != nil || before == nil || bytes.Equal(current, before) {
		return err
	}
	return p.deps.Target.Write(p.cfg.TypstCache, before)
}

// inDraft counts the removed line in again, because the check saw the file without it.
func inDraft(message, file string, removedLine int) string {
	return regexp.MustCompile(regexp.QuoteMeta(file)+`:\d+`).ReplaceAllStringFunc(message, func(place string) string {
		line, err := strconv.Atoi(place[len(file)+1:])
		if err != nil || line < removedLine {
			return place
		}
		return fmt.Sprintf("%s:%d", file, line+1)
	})
}
