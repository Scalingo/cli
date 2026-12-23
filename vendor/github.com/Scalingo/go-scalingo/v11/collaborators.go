package scalingo

import (
	"context"

	httpclient "github.com/Scalingo/go-scalingo/v11/http"
	"github.com/Scalingo/go-utils/errors/v3"
)

type CollaboratorStatus string

const (
	CollaboratorStatusPending  CollaboratorStatus = "pending"
	CollaboratorStatusAccepted CollaboratorStatus = "accepted"
	CollaboratorStatusDeleted  CollaboratorStatus = "user account deleted"
)

type CollaboratorsService interface {
	CollaboratorsList(ctx context.Context, app string) ([]Collaborator, error)
	CollaboratorAdd(ctx context.Context, app string, params CollaboratorAddParams) (Collaborator, error)
	CollaboratorRemove(ctx context.Context, app, collaboratorID string) error
	CollaboratorUpdate(ctx context.Context, app, collaboratorID string, params CollaboratorUpdateParams) (Collaborator, error)
	CollaboratorCandidatesList(ctx context.Context, app string) ([]CollaboratorCandidate, error)
}

var _ CollaboratorsService = (*Client)(nil)

type Collaborator struct {
	ID        string             `json:"id"`
	AppID     string             `json:"app_id"`
	Username  string             `json:"username"`
	Email     string             `json:"email"`
	Status    CollaboratorStatus `json:"status"`
	UserID    string             `json:"user_id"`
	IsLimited bool               `json:"is_limited"`
}

type CollaboratorsRes struct {
	Collaborators []Collaborator `json:"collaborators"`
}

type CollaboratorRes struct {
	Collaborator Collaborator `json:"collaborator"`
}

type CollaboratorCandidate struct {
	ID       string `json:"id"`
	Username string `json:"username"`
	Email    string `json:"email"`
}

type CollaboratorCandidatesRes struct {
	Candidates []CollaboratorCandidate `json:"candidates"`
}

type CollaboratorAddParams struct {
	Email     string `json:"email"`
	UserID    string `json:"user_id,omitempty"`
	IsLimited bool   `json:"is_limited"`
}

type CollaboratorAddParamsPayload struct {
	Collaborator CollaboratorAddParams `json:"collaborator"`
}

type CollaboratorUpdateParams struct {
	IsLimited bool `json:"is_limited"`
}

type CollaboratorUpdateParamsPayload struct {
	Collaborator CollaboratorUpdateParams `json:"collaborator"`
}

func (c *Client) CollaboratorsList(ctx context.Context, app string) ([]Collaborator, error) {
	var collaboratorsRes CollaboratorsRes
	err := c.ScalingoAPI().SubresourceList(ctx, appsResource, app, collaboratorsResource, nil, &collaboratorsRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "list collaborators")
	}
	return collaboratorsRes.Collaborators, nil
}

func (c *Client) CollaboratorAdd(ctx context.Context, app string, params CollaboratorAddParams) (Collaborator, error) {
	var collaboratorRes CollaboratorRes
	err := c.ScalingoAPI().SubresourceAdd(ctx, appsResource, app, collaboratorsResource, CollaboratorAddParamsPayload{params}, &collaboratorRes)
	if err != nil {
		return Collaborator{}, errors.Wrap(ctx, err, "add collaborator")
	}
	return collaboratorRes.Collaborator, nil
}

func (c *Client) CollaboratorRemove(ctx context.Context, app, collaboratorID string) error {
	err := c.ScalingoAPI().SubresourceDelete(ctx, appsResource, app, collaboratorsResource, collaboratorID)
	if err != nil {
		return errors.Wrap(ctx, err, "remove collaborator")
	}
	return nil
}

func (c *Client) CollaboratorUpdate(ctx context.Context, app, collaboratorID string, params CollaboratorUpdateParams) (Collaborator, error) {
	var collaboratorRes CollaboratorRes
	err := c.ScalingoAPI().SubresourceUpdate(ctx, appsResource, app, collaboratorsResource, collaboratorID, CollaboratorUpdateParamsPayload{params}, &collaboratorRes)
	if err != nil {
		return Collaborator{}, errors.Wrap(ctx, err, "update collaborator")
	}
	return collaboratorRes.Collaborator, nil
}

func (c *Client) CollaboratorCandidatesList(ctx context.Context, app string) ([]CollaboratorCandidate, error) {
	var res CollaboratorCandidatesRes
	err := c.ScalingoAPI().DoRequest(ctx, &httpclient.APIRequest{
		Endpoint: "/apps/" + app + "/collaborators/candidates",
	}, &res)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "list collaborator candidates")
	}
	return res.Candidates, nil
}
