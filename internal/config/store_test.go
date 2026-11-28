package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestStoreRoundTripNormalizesConfiguration(t *testing.T) {
	root := t.TempDir()
	store := NewStore(filepath.Join(root, "nested", "config.toml"))
	input := File{
		SearchDirs: []SearchDir{
			{Path: root, MaxDepth: 3},
			{Path: root, MaxDepth: 9},
		},
		ExcludedDirs: []string{"target", "node_modules", "target"},
	}
	if err := store.Save(input); err != nil {
		t.Fatal(err)
	}
	loaded, err := store.Load()
	if err != nil {
		t.Fatal(err)
	}
	if len(loaded.SearchDirs) != 1 || loaded.SearchDirs[0].MaxDepth != 3 {
		t.Fatalf("unexpected search directories: %#v", loaded.SearchDirs)
	}
	if got := strings.Join(loaded.ExcludedDirs, ","); got != "node_modules,target" {
		t.Fatalf("unexpected exclusions: %s", got)
	}
	info, err := os.Stat(store.Path)
	if err != nil {
		t.Fatal(err)
	}
	if info.Mode().Perm() != 0600 {
		t.Fatalf("configuration permissions are %o", info.Mode().Perm())
	}
}

func TestStoreUpdateDoesNotWriteInvalidConfiguration(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config.toml")
	store := NewStore(path)
	if err := store.Save(File{ExcludedDirs: []string{"target"}}); err != nil {
		t.Fatal(err)
	}
	before, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.Update(func(file *File) error {
		file.SearchDirs = []SearchDir{{Path: "", MaxDepth: 1}}
		return nil
	}); err == nil {
		t.Fatal("expected invalid update to fail")
	}
	after, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	if string(before) != string(after) {
		t.Fatalf("configuration changed after failed update: before %q after %q", before, after)
	}
}

func TestStoreRejectsUnknownFields(t *testing.T) {
	root := t.TempDir()
	path := filepath.Join(root, "config.toml")
	if err := os.WriteFile(path, []byte("unknown = true\n"), 0600); err != nil {
		t.Fatal(err)
	}
	_, err := NewStore(path).Load()
	if err == nil || !strings.Contains(err.Error(), "unknown fields") {
		t.Fatalf("unexpected error: %v", err)
	}
}
