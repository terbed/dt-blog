package output

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"
)

type DirectoryConfig struct {
	Path string
}

type Directory struct {
	path string
}

func NewDirectory(cfg *DirectoryConfig) *Directory {
	return &Directory{path: cfg.Path}
}

// Replace writes beside the old folder and swaps at the end, so a failed build never leaves half a site.
func (d *Directory) Replace(ctx context.Context, files map[string][]byte) error {
	staging := d.path + ".next"
	if err := os.RemoveAll(staging); err != nil {
		return err
	}
	for name, data := range files {
		if err := errors.Join(ctx.Err(), write(staging, name, data)); err != nil {
			return errors.Join(err, os.RemoveAll(staging))
		}
	}
	if err := os.RemoveAll(d.path); err != nil {
		return err
	}
	return os.Rename(staging, d.path)
}

func (d *Directory) Create(name string, data []byte) error {
	file := filepath.Join(d.path, filepath.FromSlash(name))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	created, err := os.OpenFile(file, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return fmt.Errorf("%s already exists", file)
	}
	if err != nil {
		return err
	}
	_, err = bytes.NewReader(data).WriteTo(created)
	return errors.Join(err, created.Close())
}

func (d *Directory) Write(name string, data []byte) error {
	return write(d.path, name, data)
}

func write(root, name string, data []byte) error {
	local := strings.TrimPrefix(path.Clean("/"+name), "/")
	file := filepath.Join(root, filepath.FromSlash(local))
	if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
		return err
	}
	return os.WriteFile(file, data, 0o644)
}
