package control

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

type StateFileConfig struct {
	Path string
}

type StateFile struct {
	path string
}

func NewStateFile(cfg *StateFileConfig) *StateFile { return &StateFile{path: cfg.Path} }

func (f *StateFile) Load() (port int, found bool) {
	data, err := os.ReadFile(f.path)
	if err != nil {
		return 0, false
	}
	port, err = strconv.Atoi(strings.TrimSpace(string(data)))
	return port, err == nil
}

func (f *StateFile) Save(port int) error {
	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(f.path, []byte(strconv.Itoa(port)+"\n"), 0o644)
}

func (f *StateFile) Remove() error {
	if err := os.Remove(f.path); !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	return nil
}
