package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

type Store struct {
	Path string
}

func NewStore(path string) Store {
	return Store{Path: path}
}

func DefaultPath() (string, error) {
	if path := os.Getenv("REX_SESSIONIZER_CONFIG_FILE"); path != "" {
		return path, nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("resolve home directory: %w", err)
	}
	return filepath.Join(home, "Library", "Application Support", "rex-sessionizer", "config.toml"), nil
}

func (s Store) Load() (File, error) {
	contents, err := os.ReadFile(s.Path)
	if err != nil {
		if os.IsNotExist(err) {
			return File{}, nil
		}
		return File{}, fmt.Errorf("read configuration %q: %w", s.Path, err)
	}
	var result File
	metadata, err := toml.Decode(string(contents), &result)
	if err != nil {
		return File{}, fmt.Errorf("decode configuration %q: %w", s.Path, err)
	}
	if undecoded := metadata.Undecoded(); len(undecoded) > 0 {
		return File{}, fmt.Errorf("configuration %q contains unknown fields: %v", s.Path, undecoded)
	}
	result, err = result.Normalize()
	if err != nil {
		return File{}, fmt.Errorf("validate configuration %q: %w", s.Path, err)
	}
	return result, nil
}

func (s Store) Save(file File) error {
	normalized, err := file.Normalize()
	if err != nil {
		return fmt.Errorf("validate configuration: %w", err)
	}
	parent := filepath.Dir(s.Path)
	if err := os.MkdirAll(parent, 0700); err != nil {
		return fmt.Errorf("create configuration directory: %w", err)
	}
	temporary, err := os.CreateTemp(parent, ".config.toml-*")
	if err != nil {
		return fmt.Errorf("create temporary configuration: %w", err)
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
		return fmt.Errorf("set configuration permissions: %w", err)
	}
	if err := toml.NewEncoder(temporary).Encode(normalized); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("encode configuration: %w", err)
	}
	if err := temporary.Sync(); err != nil {
		_ = temporary.Close()
		return fmt.Errorf("sync temporary configuration: %w", err)
	}
	if err := temporary.Close(); err != nil {
		return fmt.Errorf("close temporary configuration: %w", err)
	}
	if err := os.Rename(temporaryPath, s.Path); err != nil {
		return fmt.Errorf("replace configuration: %w", err)
	}
	removeTemporary = false
	if directory, err := os.Open(parent); err == nil {
		syncErr := directory.Sync()
		closeErr := directory.Close()
		if syncErr != nil {
			return fmt.Errorf("sync configuration directory: %w", syncErr)
		}
		if closeErr != nil {
			return fmt.Errorf("close configuration directory: %w", closeErr)
		}
	}
	return nil
}

func (s Store) Update(update func(*File) error) error {
	file, err := s.Load()
	if err != nil {
		return err
	}
	if err := update(&file); err != nil {
		return err
	}
	return s.Save(file)
}
