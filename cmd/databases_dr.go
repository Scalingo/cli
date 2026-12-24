package cmd

import (
	"context"
	"os"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/addons"
	"github.com/Scalingo/cli/cmd/autocomplete"
	"github.com/Scalingo/cli/dbdr"
	"github.com/Scalingo/cli/detect"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/cli/utils"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

var (
	databasesListCommand = cli.Command{
		Name:     "databases",
		Category: "Databases DR",
		Usage:    "List databases Dedicated Resources you own or collaborate on",
		Flags:    []cli.Flag{databaseFlag()},
		Description: CommandDescription{
			Description: "List databases Dedicated Resources across your personal space and organizations. The PROJECT column shows <ownerUsername>/<projectName> for personal projects and <organizationSlug>/<projectName> for organization projects.",
			SeeAlso:     []string{"database-info", "database-create", "database-upgrade", "database-destroy"},
		}.Render(),
		Action: func(ctx context.Context, _ *cli.Command) error {
			err := dbdr.List(ctx)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "databases")
		},
	}

	databaseInfoCommand = cli.Command{
		Name:      "database-info",
		Category:  "Databases DR",
		Usage:     "View database Dedicated Resources",
		ArgsUsage: "database-id-or-name",
		Flags:     []cli.Flag{databaseFlag()},
		Description: CommandDescription{
			Description: "View database Dedicated Resources detailed information",
			Examples: []string{
				"scalingo database-info database_id_or_name",
				"scalingo database-info --database database_id_or_name",
			},
			SeeAlso: []string{"databases", "database-create", "database-upgrade", "database-destroy"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			databaseIdentifier := c.Args().First()
			if databaseIdentifier == "" {
				databaseIdentifier = detect.ExtractDatabaseNameFromCommandLineOrEnv(c)
			}

			if databaseIdentifier == "" {
				io.Error("Please provide a database ID or name, or use --database flag")
				return cli.ShowCommandHelp(ctx, c, "database-info")
			}

			utils.CheckForConsent(ctx, databaseIdentifier, utils.ConsentTypeDBs)

			err := dbdr.Info(ctx, databaseIdentifier)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "database-info")
			_ = autocomplete.DatabasesNgListAutoComplete(ctx)
		},
	}

	databaseListPlansCommand = cli.Command{
		Name:     "database-list-plans",
		Category: "Databases DR",
		Usage:    "List the available plans for database Dedicated Resources",
		Description: CommandDescription{
			Description: "List all the available plans for database Dedicated Resources",
			Examples: []string{
				"scalingo database-list-plans postgresql-ng",
			},
			SeeAlso: []string{"databases", "database-info", "database-create", "database-upgrade", "database-destroy"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			technology := c.Args().First()
			if technology == "" {
				io.Error("Please provide a database technology")
				return cli.ShowCommandHelp(ctx, c, "database-list-plans")
			}

			err := dbdr.ListPlans(ctx, technology)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "database-list-plans")
		},
	}

	databaseCreateCommand = cli.Command{
		Name:      "database-create",
		Category:  "Databases DR",
		Usage:     "Create a database Dedicated Resources",
		ArgsUsage: "database-name",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "type", Usage: "Database type", Required: true},
			&cli.StringFlag{Name: "plan", Usage: "Database plan", Required: true},
			&cli.StringFlag{Name: "project", Usage: "Project ID", Required: false},
			&cli.BoolFlag{Name: "wait", Usage: "Wait for creation", Required: false},
			&cli.StringFlag{Name: "ip-range", Usage: "IP Range (min /25) where the database is deployed", Required: false},
		},
		Description: CommandDescription{
			Description: "Create a new database Dedicated Resources",
			Examples: []string{
				"scalingo database-create --type postgresql-ng --plan postgresql-dr-enterprise-4096 my_super_database",
				"scalingo database-create --type postgresql-ng --plan postgresql-dr-enterprise-4096 --wait my_super_database",
				"scalingo database-create --type postgresql-ng --plan postgresql-dr-enterprise-4096 --project <project-id> my_super_database",
			},
			SeeAlso: []string{"databases", "database-info", "database-upgrade", "database-destroy"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			appName := c.Args().First()
			if appName == "" {
				return cli.ShowSubcommandHelp(c)
			}

			params := scalingo.DatabaseCreateParams{
				AddonProviderID: c.String("type"),
				PlanID:          c.String("plan"),
				ProjectID:       c.String("project"),
				Name:            appName,
				IPRange:         c.String("ip-range"),
			}
			err := dbdr.Create(ctx, params, c.Bool("wait"))
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(_ context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "database-create")
		},
	}

	databaseUpgradeCommand = cli.Command{
		Name:      "database-upgrade",
		Category:  "Databases DR",
		Usage:     "Upgrade database Dedicated Resources plan",
		ArgsUsage: "database-id-or-name plan",
		Flags: []cli.Flag{
			databaseFlag(),
			&cli.BoolFlag{Name: "wait", Usage: "Wait for plan change", Required: false},
		},
		Description: CommandDescription{
			Description: "Upgrade a database Dedicated Resources plan",
			Examples: []string{
				"scalingo database-upgrade database_id_or_name postgresql-dr-enterprise-8192",
				"scalingo database-upgrade --database database_id_or_name --wait postgresql-dr-enterprise-8192",
			},
			SeeAlso: []string{"databases", "database-info", "database-create", "database-destroy"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			args := c.Args().Slice()
			var databaseIdentifier string
			var plan string

			switch len(args) {
			case 0:
				return cli.ShowCommandHelp(ctx, c, "database-upgrade")
			case 1:
				if databaseNameFromFlags(c) != "" || os.Getenv("SCALINGO_DATABASE") != "" {
					databaseIdentifier = detect.ExtractDatabaseNameFromCommandLineOrEnv(c)
					plan = args[0]
				} else {
					io.Error("Missing required argument: plan")
					return cli.ShowCommandHelp(ctx, c, "database-upgrade")
				}
			case 2:
				databaseIdentifier = args[0]
				plan = args[1]
			default:
				io.Error("Invalid number of arguments")
				return cli.ShowCommandHelp(ctx, c, "database-upgrade")
			}

			if databaseIdentifier == "" {
				io.Error("Please provide a database ID or name, or use --database flag")
				return cli.ShowCommandHelp(ctx, c, "database-upgrade")
			}
			if plan == "" {
				io.Error("Please provide a plan name")
				return cli.ShowCommandHelp(ctx, c, "database-upgrade")
			}

			utils.CheckForConsent(ctx, databaseIdentifier, utils.ConsentTypeDBs)

			err := dbdr.Upgrade(ctx, databaseIdentifier, plan, c.Bool("wait"))
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "database-upgrade")
			_ = autocomplete.DatabasesNgListAutoComplete(ctx)
		},
	}

	databaseConfigCommand = cli.Command{
		Name:      "database-config",
		Category:  "Databases DR",
		Usage:     "Configure a database Dedicated Resources",
		ArgsUsage: "database-id-or-name",
		Flags: []cli.Flag{
			databaseFlag(),
			&cli.IntFlag{Name: "maintenance-window-hour", Usage: "Configure database maintenance window starting hour (in your local timezone)"},
			&cli.StringFlag{Name: "maintenance-window-day", Usage: "Configure database maintenance window day"},
		},
		Description: CommandDescription{
			Description: "Configure a database Dedicated Resources",
			Examples: []string{
				"scalingo database-config --maintenance-window-day tuesday --maintenance-window-hour 2 database_id_or_name",
				"scalingo database-config --database database_id_or_name --maintenance-window-hour 2",
			},
			SeeAlso: []string{"databases", "database-info"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			if c.Args().Len() > 1 {
				return cli.ShowCommandHelp(ctx, c, "database-config")
			}
			databaseIdentifier := c.Args().First()
			if databaseIdentifier == "" {
				databaseIdentifier = detect.ExtractDatabaseNameFromCommandLineOrEnv(c)
			}
			if databaseIdentifier == "" {
				io.Error("Please provide a database ID or name, or use --database flag")
				return cli.ShowCommandHelp(ctx, c, "database-config")
			}

			options := addons.UpdateAddonConfigOpts{}
			if c.IsSet("maintenance-window-day") {
				options.MaintenanceWindowDay = new(c.String("maintenance-window-day"))
			}
			if c.IsSet("maintenance-window-hour") {
				options.MaintenanceWindowHour = new(c.Int("maintenance-window-hour"))
			}
			if options.MaintenanceWindowDay == nil && options.MaintenanceWindowHour == nil {
				errorQuitWithHelpMessage(ctx, errors.New(ctx, "cannot update your database without a specified option"), c, "database-config")
			}

			utils.CheckForConsent(ctx, databaseIdentifier, utils.ConsentTypeDBs)
			err := dbdr.Config(ctx, databaseIdentifier, options)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "database-config")
			_ = autocomplete.DatabasesNgListAutoComplete(ctx)
		},
	}

	databaseDestroyCommand = cli.Command{
		Name:      "database-destroy",
		Category:  "Databases DR",
		Usage:     "Delete database Dedicated Resources",
		ArgsUsage: "database-id-or-name",
		Flags:     []cli.Flag{databaseFlag()},
		Description: CommandDescription{
			Description: "Delete database Dedicated Resources",
			Examples: []string{
				"scalingo database-destroy database_id",
				"scalingo database-destroy database_name",
				"scalingo database-destroy --database database_name",
			},
			SeeAlso: []string{"databases", "database-info", "database-create", "database-upgrade"},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			databaseIdentifier := c.Args().First()
			if databaseIdentifier == "" {
				databaseIdentifier = detect.ExtractDatabaseNameFromCommandLineOrEnv(c)
			}

			if databaseIdentifier == "" {
				io.Error("Please provide a database ID or name, or use --database flag")
				return cli.ShowCommandHelp(ctx, c, "database-destroy")
			}

			utils.CheckForConsent(ctx, databaseIdentifier, utils.ConsentTypeDBs)

			err := dbdr.Destroy(ctx, databaseIdentifier)
			if err != nil {
				errorQuit(ctx, err)
			}

			return nil
		},
		ShellComplete: func(ctx context.Context, c *cli.Command) {
			_ = autocomplete.CmdFlagsAutoComplete(c, "database-destroy")
			_ = autocomplete.DatabasesNgListAutoComplete(ctx)
		},
	}
)
