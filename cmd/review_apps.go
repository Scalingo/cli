package cmd

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/cmd/autocomplete"
	"github.com/Scalingo/cli/detect"
	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	rendererjson "github.com/Scalingo/cli/internal/boundaries/out/renderer/json"
	renderertable "github.com/Scalingo/cli/internal/boundaries/out/renderer/table"
	"github.com/Scalingo/cli/reviewapps"
	"github.com/Scalingo/go-utils/errors/v3"
)

var (
	reviewAppsShowCommand = cli.Command{
		Name:     "review-apps",
		Category: "Review Apps",
		Flags: []cli.Flag{
			&appFlag,
			renderer.FlagFormat,
		},
		Usage: "Show review apps of the parent application",
		Description: CommandDescription{
			Description: "Show review apps of the parent application",
			Examples:    []string{"scalingo --app my-app review-apps", "scalingo --app my-app review-apps --format json"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			if c.Args().Len() != 0 {
				_ = cli.ShowCommandHelp(ctx, c, "review-apps")
				return nil
			}

			currentApp := detect.CurrentApp(ctx, c)
			format := renderer.Format(c.String("format"))

			var reviewAppsRenderer renderer.Renderer[[]reviewapps.ListedReviewApp]
			switch format {
			case renderer.FormatTable:
				reviewAppsRenderer = renderertable.NewReviewAppsList()
			case renderer.FormatJSON:
				reviewAppsRenderer = rendererjson.NewReviewAppsList()
			default:
				errorQuitWithHelpMessage(ctx, errors.Newf(ctx, "invalid format '%v'", format), c, "review-apps")
			}

			err := reviewapps.Show(ctx, reviewAppsRenderer, currentApp)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "review-apps")
		},
	}
)
