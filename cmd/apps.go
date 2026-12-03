package cmd

import (
	"context"
	"strings"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/apps"
	"github.com/Scalingo/cli/cmd/autocomplete"
	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/detect"
	"github.com/Scalingo/cli/internal/boundaries/out/renderer"
	rendererjson "github.com/Scalingo/cli/internal/boundaries/out/renderer/json"
	renderertable "github.com/Scalingo/cli/internal/boundaries/out/renderer/table"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/cli/utils"
	"github.com/Scalingo/go-utils/errors/v3"
)

var (
	appsCommand = cli.Command{
		Name:        "apps",
		Category:    "Global",
		Description: "List your apps and give some details about them",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "project", Usage: "Filter apps by project. The filter uses the format <ownerUsername>/<projectName>"},
			&cli.StringFlag{Name: "format", Value: string(renderer.FormatTable), Usage: "[" + string(renderer.FormatJSON) + "|" + string(renderer.FormatTable) + "]"},
		},
		Usage: "List your apps",
		Action: func(ctx context.Context, c *cli.Command) error {
			projectSlug := c.String("project")
			format := renderer.Format(c.String("format"))

			if projectSlug != "" {
				projectSlugSplit := strings.Split(projectSlug, "/")
				if len(projectSlugSplit) != 2 || (len(projectSlugSplit) == 2 && (projectSlugSplit[0] == "" || projectSlugSplit[1] == "")) {
					errorQuitWithHelpMessage(ctx, errors.New(ctx, "project filter doesn't respect the expected format"), c, "apps")
				}
			}

			var appsRenderer renderer.Renderer[[]apps.ListedApp]
			switch format {
			case renderer.FormatTable:
				currentUser, err := config.C.CurrentUser(ctx)
				if err != nil {
					errorQuit(ctx, errors.Wrap(ctx, err, "get current user"))
				}

				appsRenderer = renderertable.NewAppsList(currentUser)
			case renderer.FormatJSON:
				appsRenderer = rendererjson.NewAppsList()
			default:
				errorQuitWithHelpMessage(ctx, errors.Newf(ctx, "invalid format '%v'", format), c, "apps")
			}

			err := apps.List(ctx, appsRenderer, projectSlug)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "apps")
		},
	}

	appsInfoCommand = cli.Command{
		Name:     "apps-info",
		Category: "App Management",
		Flags:    []cli.Flag{&appFlag},
		Usage:    "Display the application information",
		Description: CommandDescription{
			Description: "Display various application information such as the force HTTPS status, the stack configured, sticky sessions, etc.",
			Examples:    []string{"scalingo apps-info --app my-app"},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			currentResource := detect.GetCurrentResource(ctx, c)
			isDB, err := utils.IsResourceDatabase(ctx, currentResource)
			if err != nil && !errors.Is(err, utils.ErrResourceNotFound) {
				errorQuit(ctx, err)
			}
			if isDB {
				io.Error("It is currently impossible to use `apps-info` on a database.")
				return nil
			}

			err = apps.Info(ctx, currentResource)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "apps-info")
		},
	}

	appsProjectSetCommand = cli.Command{
		Name:      "project-set",
		Category:  "App Management",
		Usage:     "Set the project of an app",
		ArgsUsage: "project-id",
		Flags:     []cli.Flag{&appFlag},
		Description: CommandDescription{
			Description: "Set the project of an application",
			Examples:    []string{"scalingo --app my-app project-set prj-00000000-0000-0000-0000-000000000000"},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			projectID := c.Args().First()
			if projectID == "" {
				errorQuitWithHelpMessage(ctx, errors.New(ctx, "missing project ID parameter"), c, "project-set")
			}

			currentResource := detect.GetCurrentResource(ctx, c)
			err := apps.ProjectSet(ctx, currentResource, projectID)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "project-set")
			_ = autocomplete.ProjectsGenericListAutoComplete(ctx)
		},
	}
)
