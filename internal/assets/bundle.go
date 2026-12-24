package assets

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io/fs"
	"path"
	"regexp"
	"slices"
	"strings"
)

const (
	folder            = "/assets/"
	fingerprintLength = 10
)

var stylesheetURL = regexp.MustCompile(`url\("([^":#]+)"\)`)

type Bundle struct {
	files map[string][]byte
	urls  map[string]string
}

func Load(files fs.FS) (*Bundle, error) {
	bundle := &Bundle{files: map[string][]byte{}, urls: map[string]string{}}
	var stylesheets []string
	err := fs.WalkDir(files, ".", func(name string, entry fs.DirEntry, err error) error {
		if err != nil || entry.IsDir() || strings.HasPrefix(entry.Name(), ".") {
			return err
		}
		if path.Ext(name) == ".css" {
			stylesheets = append(stylesheets, name)
			return nil
		}
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return err
		}
		bundle.add(name, data)
		return nil
	})
	if err != nil {
		return nil, err
	}
	slices.Sort(stylesheets)
	for _, name := range stylesheets {
		data, err := fs.ReadFile(files, name)
		if err != nil {
			return nil, err
		}
		linked, err := bundle.linkStylesheet(name, string(data))
		if err != nil {
			return nil, err
		}
		bundle.add(name, []byte(linked))
	}
	return bundle, nil
}

func (b *Bundle) URL(name string) (string, error) {
	url, known := b.urls[name]
	if !known {
		return "", fmt.Errorf("there is no asset %q", name)
	}
	return url, nil
}

func (b *Bundle) Files() map[string][]byte { return b.files }

func (b *Bundle) add(name string, data []byte) {
	url := folder + name
	if !strings.Contains(path.Base(name), "LICENSE") {
		sum := sha256.Sum256(data)
		extension := path.Ext(name)
		url = folder + strings.TrimSuffix(name, extension) + "." + hex.EncodeToString(sum[:])[:fingerprintLength] + extension
	}
	b.urls[name] = url
	b.files[url] = data
}

func (b *Bundle) linkStylesheet(name, css string) (string, error) {
	var missing error
	linked := stylesheetURL.ReplaceAllStringFunc(css, func(reference string) string {
		target := stylesheetURL.FindStringSubmatch(reference)[1]
		url, err := b.URL(path.Join(path.Dir(name), target))
		if err != nil {
			missing = fmt.Errorf("assets/%s: %w", name, err)
		}
		return `url("` + url + `")`
	})
	return linked, missing
}
