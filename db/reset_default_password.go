package db

import (
	"context"
	"fmt"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-utils/errors/v3"
)

func ResetDefaultPassword(ctx context.Context, app, addonID string) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}
	io.Warning("The old password will stop working. Redis and Valkey will restart.")
	io.Infof("Reset the default password for %s on %s? (y/N)\n", addonID, app)
	var answer string
	_, err = fmt.Scanln(&answer)
	if err != nil || (answer != "y" && answer != "Y") {
		return errors.New(ctx, "reset cancelled")
	}
	id, err := c.DatabaseResetDefaultPassword(ctx, app, addonID)
	if err != nil {
		return errors.Wrap(ctx, err, "reset default database password")
	}
	io.Statusf("Database password reset operation %s has been created\n", id)
	return nil
}
