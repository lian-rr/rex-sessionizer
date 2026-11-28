package cache

import (
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lian-rr/rex-sessionizer/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestScan(t *testing.T) {
	tests := []struct {
		name          string
		setup         func(t *testing.T) (config.File, string)
		wantProjects  int
		wantWarnings  int
		checkProjects func(t *testing.T, root string, projects []Project)
	}{
		{
			name: "finds git projects and skips excluded directories",
			setup: func(t *testing.T) (config.File, string) {
				root := t.TempDir()
				gitProject := filepath.Join(root, "team", "api project")
				require.NoError(t, os.MkdirAll(filepath.Join(gitProject, ".git"), 0755))
				require.NoError(t, os.MkdirAll(filepath.Join(root, "node_modules", "ignored"), 0755))
				return config.File{
					SearchDirs:   []config.SearchDir{{Path: root, MaxDepth: 3}},
					ExcludedDirs: []string{"node_modules"},
				}, gitProject
			},
			wantProjects: 1,
			checkProjects: func(t *testing.T, root string, projects []Project) {
				canonicalProject, err := filepath.EvalSymlinks(root)
				require.NoError(t, err)
				assert.Equal(t, canonicalProject, projects[0].Path)
				assert.Equal(t, filepath.Join("team", "api project"), projects[0].RelativePath)
				assert.Equal(t, "git", projects[0].Repository)
			},
		},
		{
			name: "includes folders when configured and respects depth",
			setup: func(t *testing.T) (config.File, string) {
				root := t.TempDir()
				require.NoError(t, os.MkdirAll(filepath.Join(root, "one", "two", "three"), 0755))
				return config.File{
					SearchDirs:             []config.SearchDir{{Path: root, MaxDepth: 2}},
					IncludeNonRepositories: true,
				}, root
			},
			wantProjects: 3,
			checkProjects: func(t *testing.T, _ string, projects []Project) {
				for _, project := range projects {
					assert.NotEqual(t, "three", project.RelativePath)
				}
			},
		},
		{
			name: "warns for missing root",
			setup: func(t *testing.T) (config.File, string) {
				return config.File{
					SearchDirs: []config.SearchDir{{Path: filepath.Join(t.TempDir(), "missing"), MaxDepth: 1}},
				}, ""
			},
			wantWarnings: 1,
		},
		{
			name: "deduplicates overlapping roots",
			setup: func(t *testing.T) (config.File, string) {
				root := t.TempDir()
				project := filepath.Join(root, "project")
				require.NoError(t, os.MkdirAll(filepath.Join(project, ".git"), 0755))
				return config.File{
					SearchDirs: []config.SearchDir{
						{Path: root, MaxDepth: 2},
						{Path: project, MaxDepth: 1},
					},
				}, project
			},
			wantProjects: 1,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			settings, projectPath := test.setup(t)
			index, warnings, err := Scan(settings, time.Unix(1, 0).UTC())

			require.NoError(t, err)
			assert.Len(t, index.Projects, test.wantProjects)
			assert.Len(t, warnings, test.wantWarnings)
			if test.checkProjects != nil && len(index.Projects) > 0 {
				test.checkProjects(t, projectPath, index.Projects)
			}
		})
	}
}
