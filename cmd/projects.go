package cmd

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/cmd/autocomplete"
	"github.com/Scalingo/cli/projects"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

var (
	projectsListCommand = cli.Command{
		Name:        "projects",
		Category:    "Projects",
		Usage:       "List the projects that you own",
		Description: "List all the projects of which you are an owner",
		Action: func(ctx context.Context, _ *cli.Command) error {

			err := projects.List(ctx)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "projects")
		},
	}

	projectsAddCommand = cli.Command{
		Name:      "projects-add",
		Category:  "Projects",
		Usage:     "Create a project",
		ArgsUsage: "project-name",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "org", Usage: "Organization slug in which to create the project"},
			&cli.BoolFlag{Name: "default", Value: false, Usage: "Set to true if this personal project should be the new default project"},
		},
		Description: CommandDescription{
			Description: "Create a new project, with the capability to make it the default one or to create it in an organization",
			Examples: []string{
				"scalingo projects-add my-awesome-project           # Create a new personal project",
				"scalingo projects-add --default my-awesome-project # Create a new personal project that is the default one",
				"scalingo projects-add --org my-org-1 my-project    # Create a new project in the organization with the slug my-org-1",
			},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			organizationSlug := c.String("org")
			if c.IsSet("org") && organizationSlug == "" {
				_ = cli.ShowSubcommandHelp(c)
				return errors.New(ctx, "--org expects an organization slug")
			}
			if organizationSlug != "" && c.Bool("default") {
				return errors.New(ctx, "--default can only be used when creating a personal project")
			}

			err := projects.Add(ctx, scalingo.ProjectAddParams{Name: c.Args().First(), Default: c.Bool("default")}, organizationSlug)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "projects-add")
		},
	}

	projectsUpdateCommand = cli.Command{
		Name:      "projects-update",
		Category:  "Projects",
		Usage:     "Update a project",
		ArgsUsage: "project-id",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "name", Value: "", Usage: "Change the project name"},
			&cli.StringFlag{Name: "organization", Usage: "Slug of the organization in which to move the personal project. It cannot be combined with --no-organization, --name or --default"},
			&cli.BoolFlag{Name: "no-organization", Usage: "Move the project of an organization back to the personal account of its owner. It cannot be combined with --organization, --name or --default"},
			&cli.BoolFlag{Name: "default", Value: false, Usage: "Set to `true` if you want to make this project the default one. " +
				"It cannot change from `true` to `false`. To change the default project, update an existing project to be the new default one, or create a new default project."},
		},
		Description: CommandDescription{
			Description: "Update a project by changing its name, making it the default project, or moving it between a personal account and an organization. " +
				"A project cannot be moved directly from one organization to another",
			Examples: []string{
				"scalingo projects-update --default prj-00000000-0000-0000-0000-000000000000                     # Make the project the default one",
				"scalingo projects-update --name new-project-name prj-00000000-0000-0000-0000-000000000000       # Change the project name",
				"scalingo projects-update --organization my-org-1 prj-00000000-0000-0000-0000-000000000000       # Move the personal project into the organization with the slug my-org-1",
				"scalingo projects-update --no-organization prj-00000000-0000-0000-0000-000000000000             # Move the project back to the personal account of its owner",
			},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			projectID := c.Args().First()
			if projectID == "" {
				errorQuitWithHelpMessage(ctx, errors.New(ctx, "missing project ID parameter"), c, "projects-update")
			}

			organizationSlug := c.String("organization")
			if c.IsSet("organization") && organizationSlug == "" {
				_ = cli.ShowSubcommandHelp(c)
				return errors.New(ctx, "--organization expects an organization slug")
			}
			noOrganization := c.Bool("no-organization")
			// Flags are exclusive as soon as they are set, even to a zero value like --default=false
			if c.IsSet("organization") && c.IsSet("no-organization") {
				return errors.New(ctx, "--organization and --no-organization cannot be combined")
			}
			if c.IsSet("organization") && (c.IsSet("name") || c.IsSet("default")) {
				return errors.New(ctx, "--organization cannot be combined with --name or --default")
			}
			if c.IsSet("no-organization") && (c.IsSet("name") || c.IsSet("default")) {
				return errors.New(ctx, "--no-organization cannot be combined with --name or --default")
			}
			if organizationSlug != "" {
				err := projects.AssociateOrganization(ctx, projectID, organizationSlug)
				if err != nil {
					errorQuit(ctx, err)
				}

				return nil
			}
			if noOrganization {
				err := projects.DissociateOrganization(ctx, projectID)
				if err != nil {
					errorQuit(ctx, err)
				}

				return nil
			}

			var newProjectNamePtr *string
			// Only set a new project name if a new name was provided
			if newProjectName := c.String("name"); newProjectName != "" {
				newProjectNamePtr = &newProjectName
			}

			var defaultPtr *bool
			// Only allow "default" to be true, otherwise do nothing
			def := c.Bool("default")
			if def {
				defaultPtr = &def
			}

			if newProjectNamePtr == nil && !def {
				errorQuitWithHelpMessage(ctx, errors.New(ctx, "no parameters were submitted"), c, "projects-update")
			}

			err := projects.Update(ctx, projectID, scalingo.ProjectUpdateParams{Name: newProjectNamePtr, Default: defaultPtr})
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "projects-update")
			_ = autocomplete.ProjectsGenericListAutoComplete(ctx)
		},
	}

	projectsRemoveCommand = cli.Command{
		Name:      "projects-remove",
		Category:  "Projects",
		Usage:     "Remove a project",
		ArgsUsage: "project-id",
		Description: CommandDescription{
			Description: "Remove a project, given it is not the default one",
			Examples:    []string{"scalingo projects-remove prj-00000000-0000-0000-0000-000000000000"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			projectID := c.Args().First()
			if projectID == "" {
				errorQuitWithHelpMessage(ctx, errors.New(ctx, "missing project ID parameter"), c, "projects-remove")
			}

			err := projects.Remove(ctx, projectID)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "projects-remove")
			_ = autocomplete.ProjectsGenericListAutoComplete(ctx)
		},
	}

	projectsDetailsCommand = cli.Command{
		Name:      "projects-details",
		Category:  "Projects",
		Usage:     "Get details about a project",
		ArgsUsage: "project-id",
		Description: CommandDescription{
			Description: "Get details about a project",
			Examples:    []string{"scalingo projects-details prj-00000000-0000-0000-0000-000000000000"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			projectID := c.Args().First()
			if projectID == "" {
				errorQuitWithHelpMessage(ctx, errors.New(ctx, "missing project ID parameter"), c, "projects-details")
			}

			err := projects.Get(ctx, projectID)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "projects-details")
			_ = autocomplete.ProjectsGenericListAutoComplete(ctx)
		},
	}
)
