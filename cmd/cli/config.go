package cli

import (
	"fmt"
	"io"
	"os"
	"path/filepath"

	"github.com/lian-rr/rex-sessionizer/internal/config"
)

type ConfigCommand struct {
	List      bool           `name:"list" help:"Display current configuration."`
	Paths     []string       `name:"paths" help:"Replace configured search roots. Repeat the flag for multiple values."`
	Excluded  []string       `name:"excluded" help:"Replace excluded directory names. Repeat the flag for multiple values."`
	MaxDepths []int          `name:"max-depths" help:"Set depths by configured root order. Repeat the flag for multiple values."`
	Path      PathCommand    `cmd:"" help:"Manage search roots."`
	Exclude   ExcludeCommand `cmd:"" help:"Manage excluded directory names."`
}

type PathCommand struct {
	Add    PathAddCommand    `cmd:"" help:"Add or update a search root."`
	Remove PathRemoveCommand `cmd:"" help:"Remove a search root."`
}

type PathAddCommand struct {
	Path  string `arg:"" help:"Search root path."`
	Depth int    `name:"depth" required:"" help:"Maximum traversal depth."`
}

type PathRemoveCommand struct {
	Path string `arg:"" help:"Search root path."`
}

type ExcludeCommand struct {
	Add    ExcludeAddCommand    `cmd:"" help:"Add an excluded directory name."`
	Remove ExcludeRemoveCommand `cmd:"" help:"Remove an excluded directory name."`
}

type ExcludeAddCommand struct {
	Name string `arg:"" help:"Directory name."`
}

type ExcludeRemoveCommand struct {
	Name string `arg:"" help:"Directory name."`
}

func (c *ConfigCommand) Run() error {
	store, err := defaultStore()
	if err != nil {
		return err
	}
	if c.List {
		if c.Paths != nil || c.Excluded != nil || c.MaxDepths != nil {
			return fmt.Errorf("--list cannot be combined with configuration mutations")
		}
		return list(store, os.Stdout)
	}
	if c.Paths == nil && c.Excluded == nil && c.MaxDepths == nil {
		return nil
	}
	return store.Update(func(file *config.File) error {
		if c.Paths != nil {
			return replacePaths(file, c.Paths)
		}
		if c.MaxDepths != nil {
			if len(c.MaxDepths) != len(file.SearchDirs) {
				return fmt.Errorf("--max-depths requires exactly %d values, got %d", len(file.SearchDirs), len(c.MaxDepths))
			}
			for index, depth := range c.MaxDepths {
				if depth <= 0 {
					return fmt.Errorf("max depth must be positive, got %d", depth)
				}
				file.SearchDirs[index].MaxDepth = depth
			}
		}
		if c.Excluded != nil {
			file.ExcludedDirs = append([]string(nil), c.Excluded...)
		}
		return nil
	})
}

func (c *PathAddCommand) Run() error {
	store, err := defaultStore()
	if err != nil {
		return err
	}
	if c.Depth <= 0 {
		return fmt.Errorf("depth must be positive, got %d", c.Depth)
	}
	path, err := config.NormalizePath(c.Path)
	if err != nil {
		return err
	}
	return store.Update(func(file *config.File) error {
		for index := range file.SearchDirs {
			other, normalizeErr := config.NormalizePath(file.SearchDirs[index].Path)
			if normalizeErr == nil && filepath.Clean(other) == filepath.Clean(path) {
				file.SearchDirs[index] = config.SearchDir{Path: path, MaxDepth: c.Depth}
				return nil
			}
		}
		file.SearchDirs = append(file.SearchDirs, config.SearchDir{Path: path, MaxDepth: c.Depth})
		return nil
	})
}

func (c *PathRemoveCommand) Run() error {
	store, err := defaultStore()
	if err != nil {
		return err
	}
	path, err := config.NormalizePath(c.Path)
	if err != nil {
		return err
	}
	return store.Update(func(file *config.File) error {
		remaining := file.SearchDirs[:0]
		for _, searchDir := range file.SearchDirs {
			other, normalizeErr := config.NormalizePath(searchDir.Path)
			if normalizeErr != nil || filepath.Clean(other) != filepath.Clean(path) {
				remaining = append(remaining, searchDir)
			}
		}
		file.SearchDirs = remaining
		return nil
	})
}

func (c *ExcludeAddCommand) Run() error {
	store, err := defaultStore()
	if err != nil {
		return err
	}
	if err := config.ValidateExcludedDir(c.Name); err != nil {
		return err
	}
	return store.Update(func(file *config.File) error {
		for _, name := range file.ExcludedDirs {
			if name == c.Name {
				return nil
			}
		}
		file.ExcludedDirs = append(file.ExcludedDirs, c.Name)
		return nil
	})
}

func (c *ExcludeRemoveCommand) Run() error {
	store, err := defaultStore()
	if err != nil {
		return err
	}
	return store.Update(func(file *config.File) error {
		remaining := file.ExcludedDirs[:0]
		for _, name := range file.ExcludedDirs {
			if name != c.Name {
				remaining = append(remaining, name)
			}
		}
		file.ExcludedDirs = remaining
		return nil
	})
}

func defaultStore() (config.Store, error) {
	path, err := config.DefaultPath()
	if err != nil {
		return config.Store{}, err
	}
	return config.NewStore(path), nil
}

func replacePaths(file *config.File, paths []string) error {
	oldDepths := map[string]int{}
	for _, searchDir := range file.SearchDirs {
		path, err := config.NormalizePath(searchDir.Path)
		if err == nil {
			oldDepths[path] = searchDir.MaxDepth
		}
	}
	file.SearchDirs = nil
	for _, rawPath := range paths {
		path, err := config.NormalizePath(rawPath)
		if err != nil {
			return err
		}
		depth := config.DefaultMaxDepth
		if existing, ok := oldDepths[path]; ok {
			depth = existing
		}
		file.SearchDirs = append(file.SearchDirs, config.SearchDir{Path: path, MaxDepth: depth})
	}
	return nil
}

func list(store config.Store, output io.Writer) error {
	file, err := store.Load()
	if err != nil {
		return err
	}
	fmt.Fprintln(output, "search_dirs:")
	for _, searchDir := range file.SearchDirs {
		fmt.Fprintf(output, "  - path: %s\n    max_depth: %d\n", searchDir.Path, searchDir.MaxDepth)
	}
	fmt.Fprintln(output, "excluded_dirs:")
	for _, name := range file.ExcludedDirs {
		fmt.Fprintf(output, "  - %s\n", name)
	}
	fmt.Fprintf(output, "include_non_repositories: %t\n", file.IncludeNonRepositories)
	return nil
}
