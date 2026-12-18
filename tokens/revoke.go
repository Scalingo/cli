package tokens

import (
	"context"
	"fmt"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/go-utils/errors/v3"
)

func Revoke(ctx context.Context, id string) error {
	c, err := config.ScalingoAuthClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	err = c.TokenRevoke(ctx, id)
	if err != nil {
		return errors.Wrapf(ctx, err, "revoke API token %s", id)
	}

	fmt.Printf("API token '%s' has been revoked.\n", id)
	return nil
}
