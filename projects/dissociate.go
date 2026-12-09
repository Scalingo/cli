package projects

import (
	"context"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-utils/errors/v3"
)

// DissociateOrganization moves a project of an organization back to the personal account of its owner.
func DissociateOrganization(ctx context.Context, projectID string) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	project, err := c.ProjectDissociateOrganization(ctx, projectID)
	if err != nil {
		return errors.Wrap(ctx, err, "dissociate project from organization")
	}

	io.Status(project.Name, "has been updated\n")

	return nil
}
