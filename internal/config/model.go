package config

import (
	"fmt"
	"path/filepath"
	"sort"
	"strings"
)

const DefaultMaxDepth = 5

type File struct {
	SearchDirs             []SearchDir `toml:"search_dirs"`
	ExcludedDirs           []string    `toml:"excluded_dirs"`
	Display                Display     `toml:"display"`
	IncludeNonRepositories bool        `toml:"include_non_repositories"`
}

type SearchDir struct {
	Path     string `toml:"path"`
	MaxDepth int    `toml:"max_depth"`
}

type Display struct{}

func (f File) Normalize() (File, error) {
	result := f
	result.SearchDirs = nil
	seenPaths := map[string]struct{}{}
	for _, searchDir := range f.SearchDirs {
		path, err := NormalizePath(searchDir.Path)
		if err != nil {
			return File{}, fmt.Errorf("search directory %q: %w", searchDir.Path, err)
		}
		if searchDir.MaxDepth <= 0 {
			return File{}, fmt.Errorf("search directory %q has invalid max_depth %d: must be positive", searchDir.Path, searchDir.MaxDepth)
		}
		if _, exists := seenPaths[path]; exists {
			continue
		}
		seenPaths[path] = struct{}{}
		result.SearchDirs = append(result.SearchDirs, SearchDir{Path: path, MaxDepth: searchDir.MaxDepth})
	}

	result.ExcludedDirs = nil
	seenExclusions := map[string]struct{}{}
	for _, name := range f.ExcludedDirs {
		if err := ValidateExcludedDir(name); err != nil {
			return File{}, err
		}
		if _, exists := seenExclusions[name]; exists {
			continue
		}
		seenExclusions[name] = struct{}{}
		result.ExcludedDirs = append(result.ExcludedDirs, name)
	}
	sort.Strings(result.ExcludedDirs)
	return result, nil
}

func ValidateExcludedDir(name string) error {
	if name == "" {
		return fmt.Errorf("excluded directory name must not be empty")
	}
	if name == "." || name == ".." || strings.ContainsAny(name, `/\\`) {
		return fmt.Errorf("invalid excluded directory name %q", name)
	}
	return nil
}

func NormalizePath(path string) (string, error) {
	if strings.TrimSpace(path) == "" {
		return "", fmt.Errorf("path must not be empty")
	}
	expanded, err := ExpandPath(path)
	if err != nil {
		return "", err
	}
	absolute, err := filepath.Abs(expanded)
	if err != nil {
		return "", fmt.Errorf("make path absolute: %w", err)
	}
	canonical, err := filepath.EvalSymlinks(absolute)
	if err == nil {
		absolute = canonical
	} else if !isNotExist(err) {
		return "", fmt.Errorf("resolve path %q: %w", path, err)
	}
	return filepath.Clean(absolute), nil
}
