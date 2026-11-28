package cache

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/lian-rr/rex-sessionizer/internal/config"
)

const MaxProjects = 2000

func Scan(settings config.File, now time.Time) (Index, []string, error) {
	normalized, err := settings.Normalize()
	if err != nil {
		return Index{}, nil, err
	}
	projects := make([]Project, 0)
	seen := map[string]struct{}{}
	warnings := make([]string, 0)
	excluded := make(map[string]struct{}, len(normalized.ExcludedDirs))
	for _, name := range normalized.ExcludedDirs {
		excluded[name] = struct{}{}
	}
	for _, root := range normalized.SearchDirs {
		info, statErr := os.Stat(root.Path)
		if statErr != nil {
			if os.IsNotExist(statErr) {
				warnings = append(warnings, fmt.Sprintf("search root does not exist: %s", root.Path))
				continue
			}
			return Index{}, warnings, fmt.Errorf("stat search root %q: %w", root.Path, statErr)
		}
		if !info.IsDir() {
			warnings = append(warnings, fmt.Sprintf("search root is not a directory: %s", root.Path))
			continue
		}
		err := fs.WalkDir(os.DirFS(root.Path), ".", func(relative string, entry fs.DirEntry, walkErr error) error {
			if walkErr != nil {
				return walkErr
			}
			if !entry.IsDir() {
				return nil
			}
			if relative != "." {
				if _, skip := excluded[entry.Name()]; skip {
					return fs.SkipDir
				}
			}
			depth := pathDepth(relative)
			if depth > root.MaxDepth {
				return fs.SkipDir
			}
			absolute, pathErr := filepath.Abs(filepath.Join(root.Path, relative))
			if pathErr != nil {
				return pathErr
			}
			canonical, pathErr := filepath.EvalSymlinks(absolute)
			if pathErr != nil {
				return pathErr
			}
			if _, exists := seen[canonical]; exists {
				return fs.SkipDir
			}
			isRepository := isGitRepository(absolute)
			if isRepository || normalized.IncludeNonRepositories {
				relativePath, relErr := filepath.Rel(root.Path, canonical)
				if relErr != nil {
					return relErr
				}
				if relativePath == "." {
					relativePath = "."
				}
				seen[canonical] = struct{}{}
				repository := "folder"
				if isRepository {
					repository = "git"
				}
				projects = append(projects, Project{
					Path:         canonical,
					Title:        filepath.Base(canonical),
					RelativePath: relativePath,
					Repository:   repository,
					SearchRoot:   root.Path,
					ScannedAt:    now,
				})
				if len(projects) > MaxProjects {
					return fmt.Errorf("scan found more than %d projects", MaxProjects)
				}
			}
			if isRepository {
				return fs.SkipDir
			}
			return nil
		})
		if err != nil {
			return Index{}, warnings, fmt.Errorf("scan search root %q: %w", root.Path, err)
		}
	}
	sort.Slice(projects, func(i, j int) bool {
		if projects[i].Path == projects[j].Path {
			return projects[i].SearchRoot < projects[j].SearchRoot
		}
		return projects[i].Path < projects[j].Path
	})
	return Index{Projects: projects}, warnings, nil
}

func pathDepth(path string) int {
	if path == "." || path == "" {
		return 0
	}
	return len(strings.Split(filepath.ToSlash(path), "/"))
}

func isGitRepository(path string) bool {
	info, err := os.Stat(filepath.Join(path, ".git"))
	return err == nil && (info.IsDir() || info.Mode().IsRegular())
}
