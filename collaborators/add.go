package collaborators

import (
	"context"
	"strings"

	"github.com/Scalingo/cli/config"
	"github.com/Scalingo/cli/io"
	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-utils/errors/v3"
)

func Add(ctx context.Context, app string, params scalingo.CollaboratorAddParams) error {
	c, err := config.ScalingoClient(ctx)
	if err != nil {
		return errors.Wrap(ctx, err, "get Scalingo client")
	}

	collaborator, err := addCollaborator(ctx, c, app, params)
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

// addCollaborator adds a collaborator to the app, identified by params.Email:
//   - personal app: an invitation is sent to that email.
//   - organization app: the email must belong to a member of the organization who is not a collaborator yet.
//     This member is added directly, without any invitation.
func addCollaborator(ctx context.Context, client scalingo.API, appName string, params scalingo.CollaboratorAddParams) (scalingo.Collaborator, error) {
	app, err := client.AppsShow(ctx, appName)
	if err != nil {
		return scalingo.Collaborator{}, errors.Wrap(ctx, err, "get app")
	}

	if app.Project.OrganizationID != "" {
		candidates, err := client.CollaboratorCandidatesList(ctx, appName)
		if err != nil {
			return scalingo.Collaborator{}, errors.Wrap(ctx, err, "list collaborator candidates")
		}

		userID, found := findCandidateID(candidates, params.Email)
		if !found {
			return scalingo.Collaborator{}, errors.Newf(ctx, "%s cannot be added to %s: not an eligible member of its organization, or already a collaborator", params.Email, appName)
		}
		params.UserID = userID
		params.Email = ""
	}

	collaborator, err := client.CollaboratorAdd(ctx, appName, params)
	if err != nil {
		return scalingo.Collaborator{}, errors.Wrap(ctx, err, "add collaborator")
	}

	return collaborator, nil
}

// findCandidateID returns the ID of the candidate with the given email, and whether such a candidate was found.
func findCandidateID(candidates []scalingo.CollaboratorCandidate, email string) (string, bool) {
	for _, candidate := range candidates {
		if strings.EqualFold(candidate.Email, email) {
			return candidate.ID, true
		}
	}
	return "", false
}
