package collaborators

import (
	"context"
	"strings"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

func Add(ctx context.Context, app, email string, isLimited bool) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	collaborator, err := addCollaborator(ctx, c, app, email, isLimited)
	if err != nil {
		return err
	}

	if collaborator.Status == scalingo.CollaboratorStatusAccepted {
		io.Status(collaborator.Email, "has been added as a collaborator of", app)
		return nil
	}

	io.Status(collaborator.Email, "has been invited to collaborate to", app)
	return nil
}

// addCollaborator invites the email on a personal app. On an organization app, no invitation is sent: the email
// must match an eligible member of the organization, who is added directly by user ID.
func addCollaborator(ctx context.Context, client scalingo.API, app, email string, isLimited bool) (scalingo.Collaborator, error) {
	a, err := client.AppsShow(ctx, app)
	if err != nil {
		return scalingo.Collaborator{}, errors.Wrap(ctx, err, "get app")
	}

	params := scalingo.CollaboratorAddParams{IsLimited: isLimited}
	if a.Project.OrganizationID == "" {
		params.Email = email
	} else {
		candidates, err := client.CollaboratorCandidatesList(ctx, app)
		if err != nil {
			return scalingo.Collaborator{}, errors.Wrap(ctx, err, "list collaborator candidates")
		}

		params.UserID = findCandidateID(candidates, email)
		if params.UserID == "" {
			return scalingo.Collaborator{}, errors.Newf(ctx, "%s cannot be added to %s: not an eligible member of its organization, or already a collaborator", email, app)
		}
	}

	collaborator, err := client.CollaboratorAdd(ctx, app, params)
	if err != nil {
		return scalingo.Collaborator{}, errors.Wrap(ctx, err, "add collaborator")
	}

	return collaborator, nil
}

// findCandidateID returns the ID of the candidate with the given email, or an empty string if there is none.
func findCandidateID(candidates []scalingo.CollaboratorCandidate, email string) string {
	for _, candidate := range candidates {
		if strings.EqualFold(candidate.Email, email) {
			return candidate.ID
		}
	}
	return ""
}
