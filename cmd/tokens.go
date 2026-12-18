package cmd

import (
	"context"

	"github.com/urfave/cli/v3"

	"github.com/Scalingo/cli/cmd/autocomplete"
	"github.com/Scalingo/cli/tokens"
	"github.com/Scalingo/go-utils/errors/v3"
)

var revokeTokenCommand = cli.Command{
	Name:      "tokens-revoke",
	Category:  "Global",
	Usage:     "Revoke an API token",
	ArgsUsage: "token-id",
	Description: CommandDescription{
		Description: "Revoke an API token. A revoked token can no longer be used to authenticate.",
		Examples:    []string{"scalingo tokens-revoke 7212518c-7eb3-47fd-a6da-a627d767d7eb"},
		SeeAlso:     []string{"logout"},
	}.Render(),

	Action: func(ctx context.Context, c *cli.Command) error {
		if c.Args().Len() != 1 {
			_ = cli.ShowSubcommandHelp(c)
			return errors.New(ctx, "tokens-revoke expects exactly 1 argument: token-id")
		}
		err := tokens.Revoke(ctx, c.Args().First())
		if err != nil {
			errorQuit(ctx, err)
		}
		return nil
	},
	ShellComplete: func(_ context.Context, c *cli.Command) {
		_ = autocomplete.CmdFlagsAutoComplete(c, "tokens-revoke")
	},
}
