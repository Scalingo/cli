package projects

import (
	"context"

	"github.com/Scalingo/cli/utils"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-scalingo/v11/debug"
	"github.com/Scalingo/go-utils/errors/v3"
)

// organizationIDFromSlug resolves an organization slug to its ID with a single organizations read.
func organizationIDFromSlug(ctx context.Context, client scalingo.OrganizationsService, slug string) (string, error) {
	organizations, err := client.OrganizationsList(ctx)
	if err != nil {
		return "", errors.Wrap(ctx, err, "list organizations")
	}

	for _, organization := range organizations {
		if organization.Slug == slug && organization.ID != "" {
			return organization.ID, nil
		}
	}

	return "", errors.Newf(ctx, "organization %q not found", slug)
}

// ProjectSlug returns "<owner username>/<project name>" for a personal project and
// "<organization slug>/<project name>" for a project of an organization.
// It returns an empty string when the project has no ID or no name, when the owner username of a personal
// project is unknown, or when the organization cannot be resolved. A failure must not fail the caller,
// which keeps its own output.
// It performs at most one project read, and one organizations read for a project of an organization.
func ProjectSlug(ctx context.Context, client scalingo.API, projectID string) string {
	if projectID == "" {
		return ""
	}

	project, err := client.ProjectGet(ctx, projectID)
	if err != nil {
		debug.Printf("[Projects] Fail to get the project %s: %v\n", projectID, err)
		return ""
	}
	if project.Name == "" {
		return ""
	}
	if project.OrganizationID == "" {
		if project.Owner.Username == "" {
			return ""
		}
		return utils.ProjectLabel(project.Owner.Username, project.Name)
	}

	organizations, err := client.OrganizationsList(ctx)
	if err != nil {
		debug.Printf("[Projects] Fail to list the organizations: %v\n", err)
		return ""
	}

	for _, organization := range organizations {
		if organization.ID == project.OrganizationID && organization.Slug != "" {
			return utils.ProjectLabel(organization.Slug, project.Name)
		}
	}

	return ""
}
