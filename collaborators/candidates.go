package collaborators

import (
	"context"

	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

// listCandidates returns the organization members who can be added as collaborators of the app.
func listCandidates(ctx context.Context, client scalingo.API, app string) ([]scalingo.CollaboratorCandidate, error) {
	a, err := client.AppsShow(ctx, app)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get app")
	}
	if a.Project.OrganizationID == "" {
		return nil, errors.Newf(ctx, "%s does not belong to an organization", app)
	}

	candidates, err := client.CollaboratorCandidatesList(ctx, app)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "list collaborator candidates")
	}

	return candidates, nil
}
