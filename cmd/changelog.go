package cmd

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/cmd/autocomplete"
	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/update"
)

var (
	changelogCommand = cli.Command{
		Name:     "changelog",
		Category: "CLI Internals",
		Usage:    "Show the Scalingo CLI changelog from last version",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "since", Usage: "Show releases after this version"},
			&cli.StringFlag{Name: "to", Value: config.Version, Usage: "Last version to include with --since"},
		},
		Description: CommandDescription{
			Description: "Show the Scalingo CLI changelog from last version",
			Examples:    []string{"scalingo changelog"},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			var err error
			if since := c.String("since"); since != "" {
				err = update.ShowChangelogSince(ctx, since, c.String("to"))
			} else {
				err = update.ShowLastChangelog(ctx)
			}
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "changelog")
		},
	}
)
