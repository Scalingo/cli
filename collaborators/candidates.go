package collaborators

import (
	"context"
	"os"

	"github.com/olekukonko/tablewriter"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

func ListCandidates(ctx context.Context, app string) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	candidates, err := listCandidates(ctx, c, app)
	if err != nil {
		return err
	}

	if len(candidates) == 0 {
		io.Status("No organization member can be added to", app)
		return nil
	}

	t := tablewriter.NewWriter(os.Stdout)
	t.Header([]string{"Email", "Username"})
	for _, candidate := range candidates {
		_ = t.Append([]string{candidate.Email, candidate.Username})
	}
	_ = t.Render()
	return nil
}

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
