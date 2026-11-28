package cli

import (
	"github.com/alecthomas/kong"
)

type CLI struct {
	Config ConfigCommand `cmd:"" help:"Manage persistent configuration."`
	Scan   ScanCommand   `cmd:"" help:"Discover projects and update the cache."`
	List   ListCommand   `cmd:"" help:"List directories in the project cache."`
}

func Start() {
	var cli CLI
	ctx := kong.Parse(&cli, kong.Name("res"), kong.Description("Rex project sessionizer"))
	if err := ctx.Validate(); err != nil {
		ctx.Fatalf("%s", err)
	}
	if err := ctx.Run(); err != nil {
		ctx.Fatalf("%s", err)
	}
}
