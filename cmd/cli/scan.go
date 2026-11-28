package cli

import (
	"fmt"
	"os"
	"time"

	"github.com/lian-rr/rex-sessionizer/internal/cache"
	"github.com/lian-rr/rex-sessionizer/internal/config"
)

type ScanCommand struct {
	Verbose bool `name:"verbose" help:"Print scan warnings and a summary."`
}

func (c *ScanCommand) Run() error {
	configPath, err := config.DefaultPath()
	if err != nil {
		return err
	}
	settings, err := config.NewStore(configPath).Load()
	if err != nil {
		return err
	}
	index, warnings, err := cache.Scan(settings, time.Now().UTC())
	if err != nil {
		return err
	}
	cachePath, err := cache.DefaultPath()
	if err != nil {
		return err
	}
	if err := cache.NewStore(cachePath).Save(index); err != nil {
		return err
	}
	if c.Verbose {
		for _, warning := range warnings {
			fmt.Fprintf(os.Stderr, "warning: %s\n", warning)
		}
		fmt.Fprintf(os.Stdout, "scanned %d projects\n", len(index.Projects))
	}
	return nil
}
