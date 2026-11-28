package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/lian-rr/rex-sessionizer/internal/cache"
)

type ListCommand struct{}

func (c *ListCommand) Run() error {
	cachePath, err := cache.DefaultPath()
	if err != nil {
		return err
	}
	return listProjects(cache.NewStore(cachePath), os.Stdout)
}

func listProjects(store cache.Store, output io.Writer) error {
	index, err := store.Load()
	if err != nil {
		return err
	}
	if len(index.Projects) == 0 {
		return fmt.Errorf("project cache is empty; run res scan first")
	}
	for _, project := range index.Projects {
		fmt.Fprintln(output, project.Path)
	}
	return nil
}
