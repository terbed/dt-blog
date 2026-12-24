package typst

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
)

type Entry struct {
	Source string `json:"source"`
	MathML string `json:"mathml"`
}

type Record struct {
	Version  string           `json:"typst"`
	Formulas map[string]Entry `json:"formulas"`
}

type CacheFileConfig struct {
	Path string
}

type CacheFile struct {
	path string
}

func NewCacheFile(cfg *CacheFileConfig) *CacheFile {
	return &CacheFile{path: cfg.Path}
}

func (c *CacheFile) Load() (Record, error) {
	data, err := os.ReadFile(c.path)
	if errors.Is(err, fs.ErrNotExist) {
		return Record{}, nil
	}
	if err != nil {
		return Record{}, err
	}
	var record Record
	if err := json.Unmarshal(data, &record); err != nil {
		return Record{}, fmt.Errorf("%s: %w", c.path, err)
	}
	return record, nil
}

func (c *CacheFile) Save(record Record) error {
	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetEscapeHTML(false)
	encoder.SetIndent("", "  ")
	if err := encoder.Encode(record); err != nil {
		return err
	}
	return os.WriteFile(c.path, data.Bytes(), 0o644)
}
