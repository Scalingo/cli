package cmd

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/db"
	dbUsers "github.com/Scalingo/cli/db/users"
	"github.com/Scalingo/cli/detect"
	"github.com/Scalingo/cli/utils"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

var (
	databaseEnableFeature = cli.Command{
		Name:      "database-enable-feature",
		Category:  "Addons",
		Usage:     "Enable a togglable feature from a database",
		ArgsUsage: "feature-id",
		Flags: []cli.Flag{&appFlag, &addonFlag, databaseFlag(), &cli.BoolFlag{
			Name:  "synchronous",
			Usage: "Wait for the feature to be enabled synchronously",
		}},
		Description: CommandDescription{
			Description: "Enable a togglable feature from a database",
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid database-enable-feature force-ssl",
				"scalingo --app myapp --addon addon-uuid database-enable-feature --synchronous force-ssl",
				"scalingo --app myapp --addon addon-uuid database-enable-feature publicly-available",
			},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)
			if c.NArg() != 1 {
				errorQuit(ctx, errors.New(ctx, "feature argument should be specified"))
			}
			feature := c.Args().First()
			err := db.EnableFeature(ctx, c, currentResource, addonName, feature)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
	}

	databaseDisableFeature = cli.Command{
		Name:      "database-disable-feature",
		Category:  "Addons",
		Usage:     "Enable a togglable feature from a database",
		ArgsUsage: "feature-id",
		Flags:     []cli.Flag{&appFlag, &addonFlag, databaseFlag()},
		Description: CommandDescription{
			Description: "Disable a togglable feature from a database",
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid database-disable-feature force-ssl",
				"scalingo --app myapp --addon addon-uuid database-disable-feature publicly-available",
			},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)
			if c.NArg() != 1 {
				errorQuit(ctx, errors.New(ctx, "feature argument should be specified"))
			}
			feature := c.Args().First()
			err := db.DisableFeature(ctx, currentResource, addonName, feature)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
	}

	databaseBackupsConfig = cli.Command{
		Name:     "backups-config",
		Category: "Addons",
		Usage:    "Configure the periodic backups of a database",
		Flags: []cli.Flag{&appFlag, &addonFlag, databaseFlag(), &cli.StringFlag{
			Name:  "schedule-at",
			Usage: "Enable daily backups and schedule them at the specified hour of the day (in local time zone). It is also possible to specify the timezone to use.",
		}, &cli.BoolFlag{
			Name:  "unschedule",
			Usage: "Disable the periodic backups",
		}},
		Description: CommandDescription{
			Description: "Configure the periodic backups of a database",
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid backups-config --schedule-at 3",
				"scalingo --app myapp --addon addon-uuid backups-config --schedule-at \"3 Europe/Paris\"",
				"scalingo --app myapp --addon addon-uuid backups-config --unschedule",
			},
			SeeAlso: []string{"addons", "backup-download"},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)

			params := scalingo.DatabaseUpdatePeriodicBackupsConfigParams{}
			scheduleAtFlag := c.String("schedule-at")
			disable := c.Bool("unschedule")
			if scheduleAtFlag != "" && disable {
				errorQuit(ctx, errors.New(ctx, "you cannot use both --schedule-at and --unschedule at the same time"))
			}

			if disable {
				description := "Disabling periodic backups will prevent Scalingo from restoring your database in case of data loss or corruption. Backups are a critical safeguard, and we strongly recommend keeping them enabled."
				continueB := askContinue(ctx, "Do you want to disable the periodic backups?", description)
				if !continueB {
					errorQuit(ctx, errors.New(ctx, "periodic backups are still enabled"))
					return nil
				}

				params.Enabled = utils.BoolPtr(false)
			}
			if scheduleAtFlag != "" {
				params.Enabled = utils.BoolPtr(true)
				scheduleAtHour, loc, err := parseScheduleAtFlag(scheduleAtFlag)
				if err != nil {
					errorQuit(ctx, err)
				}
				localTime := time.Date(1986, 7, 22, scheduleAtHour, 0, 0, 0, loc)
				hour := localTime.UTC().Hour()
				params.ScheduledAt = &hour
			}

			if disable || scheduleAtFlag != "" {
				err := db.BackupsConfiguration(ctx, currentResource, addonName, params)
				if err != nil {
					errorQuit(ctx, err)
				}
			}
			return nil
		},
	}

	databaseListUsers = cli.Command{
		Name:     "database-users-list",
		Aliases:  []string{"database-list-users"},
		Category: "Addons",
		Usage:    "Print database's users",
		Flags:    []cli.Flag{&appFlag, &addonFlag, databaseFlag()},
		Description: CommandDescription{
			Description: `List the users of a database

Only available on ` + fmt.Sprintf("%s", dbUsers.SupportedAddons),
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid database-users-list",
			},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)

			err := dbUsers.List(ctx, currentResource, addonName)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
	}

	databaseDeleteUser = cli.Command{
		Name:      "database-users-delete",
		Aliases:   []string{"database-delete-user"},
		Category:  "Addons",
		ArgsUsage: "user",
		Usage:     "Delete a database's user",
		Flags:     []cli.Flag{&appFlag, &addonFlag, databaseFlag()},
		Description: CommandDescription{
			Description: `Delete the given user of a database

Only available on ` + fmt.Sprintf("%s", dbUsers.SupportedAddons),
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid database-users-delete my_user",
			},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			if c.Args().Len() != 1 {
				return cli.ShowCommandHelp(ctx, c, "database-users-delete")
			}

			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)

			username := c.Args().First()

			err := dbUsers.DeleteUser(ctx, currentResource, addonName, username)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
	}

	databaseCreateUser = cli.Command{
		Name:      "database-users-create",
		Aliases:   []string{"database-create-user"},
		Category:  "Addons",
		ArgsUsage: "user",
		Usage:     "Create new database user",
		Flags: []cli.Flag{
			&appFlag,
			&addonFlag,
			databaseFlag(),
			&cli.BoolFlag{Name: "read-only", Usage: "Create a user with read-only rights"},
		},
		Description: CommandDescription{
			Description: `Create new database user

Only available on ` + fmt.Sprintf("%s", dbUsers.SupportedAddons),
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid database-users-create my_user",
				"scalingo --app myapp --addon addon-uuid database-users-create --read-only my_user",
			},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			if c.NArg() != 1 {
				return cli.ShowCommandHelp(ctx, c, "database-users-create")
			}

			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)

			username := c.Args().First()

			err := dbUsers.CreateUser(ctx, currentResource, addonName, username, c.Bool("read-only"))
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
	}
	databaseResetDefaultPassword = cli.Command{
		Name:     "database-reset-default-password",
		Category: "Addons",
		Usage:    "Start a default database password reset",
		Flags:    []cli.Flag{&appFlag, &addonFlag, databaseFlag()},
		Description: CommandDescription{
			Description: "Rotate the default password. Redis and Valkey restart during the reset.",
			Examples: []string{
				"scalingo --app my-app --addon postgresql database-reset-default-password",
				"scalingo --database my-db database-reset-default-password",
			},
		}.Render(),
		Action: func(ctx context.Context, c *cli.Command) error {
			if c.NArg() != 0 {
				return errors.New(ctx, "this command takes no arguments")
			}
			database := detect.ExtractDatabaseNameFromCommandLineOrEnv(c)
			if database != "" {
				for _, command := range c.Lineage() {
					if command.IsSet("app") || command.IsSet("addon") {
						return errors.New(ctx, "cannot combine --database with --app or --addon")
					}
				}
			}
			resource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, resource, utils.ConsentTypeDBs)
			return db.ResetDefaultPassword(ctx, resource, addonUUIDFromFlags(ctx, c, resource, true))
		},
	}
	databaseUpdateUserPassword = cli.Command{
		Name:      "database-users-update-password",
		Aliases:   []string{"database-update-user-password"},
		Category:  "Addons",
		ArgsUsage: "user",
		Usage:     "Update a database user's password",
		Flags: []cli.Flag{
			&appFlag,
			&addonFlag,
			databaseFlag(),
		},
		Description: CommandDescription{
			Description: `Update password for unprotected database user.

Only available on ` + fmt.Sprintf("%s", dbUsers.SupportedAddons),
			Examples: []string{
				"scalingo --app myapp --addon addon-uuid database-users-update-password my_user",
			},
		}.Render(),

		Action: func(ctx context.Context, c *cli.Command) error {
			if c.NArg() < 1 {
				return cli.ShowCommandHelp(ctx, c, "database-users-update-password")
			}

			currentResource := detect.GetCurrentResource(ctx, c)
			utils.CheckForConsent(ctx, currentResource, utils.ConsentTypeDBs)

			addonName := addonUUIDFromFlags(ctx, c, currentResource, true)

			username := c.Args().First()

			err := dbUsers.UpdateUserPassword(ctx, currentResource, addonName, username)
			if err != nil {
				errorQuit(ctx, err)
			}
			return nil
		},
	}
)

func parseScheduleAtFlag(flag string) (int, *time.Location, error) {
	scheduleAtHour, err := strconv.Atoi(flag)
	if err == nil {
		// In this case, the schedule-at flag equals a single number
		return scheduleAtHour, time.Local, nil
	}

	validationError := errors.NewValidationErrorsBuilder()

	// From now on the schedule-at flag is a number and a timezone such as
	// "3 Europe/Paris"
	s := strings.Split(flag, " ")
	if len(s) < 2 {
		validationError = validationError.Set("schedule-at", "only contains two space-separated fields")
		return -1, nil, validationError.Build()
	}
	scheduleAtTime := s[0]
	scheduleAtTimezone := s[1]

	// If client writes "4:00" or "4h00", we only want to keep "4" in scheduleAtTime
	re := regexp.MustCompile(`([:hH].*)|[0]+`)
	scheduleAtTime = re.ReplaceAllString(scheduleAtTime, "")

	scheduleAtHour, err = strconv.Atoi(scheduleAtTime)
	if err != nil {
		validationError = validationError.Set("schedule-at", "first field must be a digit representing the hour")
		return -1, nil, validationError.Build()
	}

	loc, err := time.LoadLocation(scheduleAtTimezone)
	if err != nil {
		validationError = validationError.Set("schedule-at", "unknown timezone"+s[1])
		return -1, nil, validationError.Build()
	}

	return scheduleAtHour, loc, nil
}
