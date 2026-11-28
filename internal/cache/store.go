package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
)

type Store struct {
	Path string
}

func NewStore(path string) Store {
	return Store{Path: path}
}

func DefaultPath() (string, error) {
	if path := os.Getenv("REX_SESSIONIZER_CACHE_FILE"); path != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, "Library", "Application Support", "rex-sessionizer", "projects.json"), nil
}

func (s Store) Load() (Index, error) {
	contents, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return Index{}, nil
		}
		return Index{}, fmt.Errorf("read project cache %q: %w", s.Path, err)
	}
	var index Index
	if err := json.Unmarshal(contents, &index); err != nil {
		return Index{}, fmt.Errorf("decode project cache %q: %w", s.Path, err)
	}
	return index, nil
}

func (s Store) Save(index Index) error {
	contents, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		return fmt.Errorf("encode project cache: %w", err)
	}
	contents = append(contents, '\n')
	parent := filepath.Dir(s.Path)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return fmt.Errorf("create cache directory: %w", err)
	}
	temporary, err := os.CreateTemp(parent, ".projects.json-*")
	if err != nil {
		return fmt.Errorf("create temporary project cache: %w", err)
	}
	temporaryPath := temporary.Name()
	removeTemporary := true
	defer func() {
		if removeTemporary {
			_ = os.Remove(temporaryPath)
		}
	}()
	if err := temporary.Chmod(0600); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("set project cache permissions: %w", err)
	}
	if _, err := temporary.Write(contents); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("write temporary project cache: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync temporary project cache: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary project cache: %w", err)
	}
	if err := os.Rename(temporaryPath, s.Path); err != nil {
		return fmt.Errorf("replace project cache: %w", err)
	}
	removeTemporary = false
	directory, err := os.Open(parent)
	if err != nil {
		return nil
	}
	syncErr := directory.Sync()
	closeErr := directory.Close()
	if syncErr != nil {
		return fmt.Errorf("sync cache directory: %w", syncErr)
	}
	if closeErr != nil {
		return fmt.Errorf("close cache directory: %w", closeErr)
	}
	return nil
}
