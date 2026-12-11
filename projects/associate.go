package projects

import (
	"context"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

// AssociateOrganization moves a personal project into the organization identified by organizationSlug.
func AssociateOrganization(ctx context.Context, projectID, organizationSlug string) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	project, err := associateOrganization(ctx, c, projectID, organizationSlug)
	if err != nil {
		return err
	}

	io.Statusf("%s/%s has been updated\n", organizationSlug, project.Name)

	return nil
}

// associateOrganization resolves the organization slug to its ID, then moves the project into this organization.
func associateOrganization(ctx context.Context, client scalingo.API, projectID, organizationSlug string) (scalingo.Project, error) {
	organizationID, err := organizationIDFromSlug(ctx, client, organizationSlug)
	if err != nil {
		return scalingo.Project{}, errors.Wrapf(ctx, err, "get the ID of organization %s", organizationSlug)
	}

	project, err := client.ProjectAssociateOrganization(ctx, projectID, organizationID)
	if err != nil {
		return scalingo.Project{}, errors.Wrapf(ctx, err, "move project %s into organization %s", projectID, organizationSlug)
	}

	return project, nil
}
