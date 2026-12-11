package projects

import (
	"context"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

// DissociateOrganization moves a project of an organization back to the personal account of its owner.
func DissociateOrganization(ctx context.Context, projectID string) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	project, err := dissociateOrganization(ctx, c, projectID)
	if err != nil {
		return err
	}

	io.Status(project.Name, "has been updated\n")

	return nil
}

// dissociateOrganization moves the project back to the personal account of its owner and returns it.
func dissociateOrganization(ctx context.Context, client scalingo.API, projectID string) (scalingo.Project, error) {
	project, err := client.ProjectDissociateOrganization(ctx, projectID)
	if err != nil {
		return scalingo.Project{}, errors.Wrapf(ctx, err, "move project %s back to the personal account of its owner", projectID)
	}

	return project, nil
}
