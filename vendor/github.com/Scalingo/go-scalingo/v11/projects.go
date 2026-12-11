package scalingo

import (
	"context"
	"time"

	"github.com/Scalingo/go-utils/errors/v3"
)

type ProjectsService interface {
	ProjectsList(ctx context.Context) ([]Project, error)
	ProjectsListByOrganization(ctx context.Context, organizationID string) ([]Project, error)
	ProjectAdd(ctx context.Context, params ProjectAddParams) (Project, error)
	ProjectUpdate(ctx context.Context, projectID string, params ProjectUpdateParams) (Project, error)
	ProjectAssociateOrganization(ctx context.Context, projectID string, organizationID string) (Project, error)
	ProjectDissociateOrganization(ctx context.Context, projectID string) (Project, error)
	ProjectGet(ctx context.Context, projectID string) (Project, error)
	ProjectDelete(ctx context.Context, projectID string) error
	ProjectPrivateNetworkGet(ctx context.Context, projectID string) (ProjectPrivateNetwork, error)
}

var _ ProjectsService = (*Client)(nil)

type Project struct {
	ID             string          `json:"id"`
	Name           string          `json:"name"`
	Default        bool            `json:"default"`
	Flags          map[string]bool `json:"flags"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Owner          Owner           `json:"owner"`
	OrganizationID string          `json:"organization_id"`
}

type ProjectPrivateNetwork struct {
	ID           string   `json:"id"`
	Subnet       string   `json:"subnet"`
	Gateway      string   `json:"gateway"`
	MaxIPsCount  int      `json:"max_ips_count"`
	UsedIPsCount int      `json:"used_ips_count"`
	UsedIPs      []string `json:"used_ips"`
}

type ProjectsRes struct {
	Projects []Project `json:"projects"`
}

type ProjectRes struct {
	Project Project `json:"project"`
}

type ProjectAddParams struct {
	Name           string `json:"name"`
	Default        bool   `json:"default"`
	OrganizationID string `json:"organization_id,omitempty"`
}

type projectAddParamsPayload struct {
	Project ProjectAddParams `json:"project"`
}

// ProjectUpdateParams holds the attribute to update a project.
// The omitempty directive is required because the API doesn't handle eg `"default": null` so the field cannot be set.
type ProjectUpdateParams struct {
	Name    *string `json:"name,omitempty"`
	Default *bool   `json:"default,omitempty"`
}

type projectUpdateParamsPayload struct {
	Project ProjectUpdateParams `json:"project"`
}

type projectOrganizationParams struct {
	OrganizationID string `json:"organization_id"`
}

type projectOrganizationParamsPayload struct {
	Project projectOrganizationParams `json:"project"`
}

func (c *Client) ProjectsList(ctx context.Context) ([]Project, error) {
	return c.projectsList(ctx, nil)
}

// ProjectsListByOrganization lists the projects of the organization identified by its UUID.
// ProjectsList only returns the projects of the user's personal scope.
func (c *Client) ProjectsListByOrganization(ctx context.Context, organizationID string) ([]Project, error) {
	params := map[string]string{"organization_id": organizationID}
	return c.projectsList(ctx, params)
}

func (c *Client) projectsList(ctx context.Context, params any) ([]Project, error) {
	var projectsRes ProjectsRes
	err := c.ScalingoAPI().ResourceList(ctx, projectResource, params, &projectsRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "list projects")
	}

	return projectsRes.Projects, nil
}

func (c *Client) ProjectAdd(ctx context.Context, params ProjectAddParams) (Project, error) {
	var projectRes ProjectRes
	err := c.ScalingoAPI().ResourceAdd(ctx, projectResource, projectAddParamsPayload{Project: params}, &projectRes)
	if err != nil {
		return Project{}, errors.Wrap(ctx, err, "add project")
	}

	return projectRes.Project, nil
}

func (c *Client) ProjectUpdate(ctx context.Context, projectID string, params ProjectUpdateParams) (Project, error) {
	var projectRes ProjectRes
	err := c.ScalingoAPI().ResourceUpdate(ctx, projectResource, projectID, projectUpdateParamsPayload{Project: params}, &projectRes)
	if err != nil {
		return Project{}, errors.Wrap(ctx, err, "update project")
	}

	return projectRes.Project, nil
}

// ProjectAssociateOrganization moves a personal project into the organization identified by its UUID.
func (c *Client) ProjectAssociateOrganization(ctx context.Context, projectID string, organizationID string) (Project, error) {
	if organizationID == "" {
		return Project{}, errors.New(ctx, "organization ID is required")
	}

	return c.projectUpdateOrganization(ctx, projectID, organizationID)
}

// ProjectDissociateOrganization moves a project of an organization back to the personal scope of its owner.
func (c *Client) ProjectDissociateOrganization(ctx context.Context, projectID string) (Project, error) {
	return c.projectUpdateOrganization(ctx, projectID, "")
}

func (c *Client) projectUpdateOrganization(ctx context.Context, projectID string, organizationID string) (Project, error) {
	var projectRes ProjectRes
	payload := projectOrganizationParamsPayload{Project: projectOrganizationParams{OrganizationID: organizationID}}
	err := c.ScalingoAPI().ResourceUpdate(ctx, projectResource, projectID, payload, &projectRes)
	if err != nil {
		return Project{}, errors.Wrap(ctx, err, "update project organization")
	}

	return projectRes.Project, nil
}

func (c *Client) ProjectGet(ctx context.Context, projectID string) (Project, error) {
	var projectRes ProjectRes
	err := c.ScalingoAPI().ResourceGet(ctx, projectResource, projectID, nil, &projectRes)
	if err != nil {
		return Project{}, errors.Wrap(ctx, err, "get project")
	}

	return projectRes.Project, nil
}

func (c *Client) ProjectDelete(ctx context.Context, projectID string) error {
	err := c.ScalingoAPI().ResourceDelete(ctx, projectResource, projectID)
	if err != nil {
		return errors.Wrap(ctx, err, "delete project")
	}

	return nil
}

func (c *Client) ProjectPrivateNetworkGet(ctx context.Context, projectID string) (ProjectPrivateNetwork, error) {
	var privateNetwork ProjectPrivateNetwork
	err := c.ScalingoAPI().SubresourceList(ctx, projectResource, projectID, privateNetworkResource, nil, &privateNetwork)
	if err != nil {
		return ProjectPrivateNetwork{}, errors.Wrap(ctx, err, "get project private network")
	}

	return privateNetwork, nil
}
