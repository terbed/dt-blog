package typst_test

import (
	"os"
	"path/filepath"
	"testing"

	"terbe.dev/site/internal/typst"
)

func TestTheCacheFileReadsBackWhatItWrote(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	cache := typst.NewCacheFile(&typst.CacheFileConfig{Path: path})
	if empty, err := cache.Load(); err != nil || empty.Formulas != nil {
		t.Errorf("got %+v, %v", empty, err)
	}
	record := typst.Record{Version: "0.15.1", Formulas: map[string]typst.Entry{
		"b": {Source: "$b$", MathML: "<math></math>"}, "a": {Source: "$a$", MathML: "<math></math>"},
	}}
	if err := cache.Save(record); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	want := `{
  "typst": "0.15.1",
  "formulas": {
    "a": {
      "source": "$a$",
      "mathml": "<math></math>"
    },
    "b": {
      "source": "$b$",
      "mathml": "<math></math>"
    }
  }
}
`
	if string(data) != want {
		t.Errorf("got %s", data)
	}
	if loaded, err := cache.Load(); err != nil || loaded.Formulas["b"] != record.Formulas["b"] {
		t.Errorf("got %+v, %v", loaded, err)
	}
}

func TestADamagedCacheFileIsNamed(t *testing.T) {
	path := filepath.Join(t.TempDir(), "cache.json")
	if err := os.WriteFile(path, []byte("{"), 0o644); err != nil {
		t.Fatal(err)
	}
	_, err := typst.NewCacheFile(&typst.CacheFileConfig{Path: path}).Load()
	assertFails(t, err, "cache.json: ")
}
