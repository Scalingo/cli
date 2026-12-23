package scalingo

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"

	httpclient "github.com/Scalingo/go-scalingo/v11/http"
	"github.com/Scalingo/go-utils/errors/v3"
)

type AppStatus string

const (
	AppStatusNew        AppStatus = "new"
	AppStatusRunning    AppStatus = "running"
	AppStatusStopped    AppStatus = "stopped"
	AppStatusScaling    AppStatus = "scaling"
	AppStatusRestarting AppStatus = "restarting"
)

type AppsService interface {
	AppsList(ctx context.Context) ([]*App, error)
	AppsListByOrganization(ctx context.Context, organizationID string) ([]*App, error)
	AppsShow(ctx context.Context, appName string) (*App, error)
	AppsDestroy(ctx context.Context, name string, currentName string) error
	AppsRename(ctx context.Context, name string, newName string) (*App, error)
	AppsTransfer(ctx context.Context, name string, email string) (*App, error)
	AppsSetStack(ctx context.Context, name string, stackID string) (*App, error)
	AppsRestart(ctx context.Context, app string, scope *AppsRestartParams) (string, error)
	AppsCreate(ctx context.Context, opts AppsCreateOpts) (*App, error)
	AppsStats(ctx context.Context, app string) (*AppStatsRes, error)
	AppsContainerTypes(ctx context.Context, app string) ([]ContainerType, error)
	AppsContainersPs(ctx context.Context, app string) ([]Container, error)
	AppsScale(ctx context.Context, app string, params *AppsScaleParams) ([]ContainerType, string, error)
	AppsForceHTTPS(ctx context.Context, name string, enable bool) (*App, error)
	AppsFirewallRulesList(ctx context.Context, name string) ([]AppFirewallRule, error)
	AppsFirewallRuleShow(ctx context.Context, name string, ruleID string) (*AppFirewallRule, error)
	AppsFirewallRuleCreate(ctx context.Context, name string, params AppFirewallRuleParams) (*AppFirewallRule, error)
	AppsFirewallRuleDelete(ctx context.Context, name string, ruleID string) error
	AppsStickySession(ctx context.Context, name string, enable bool) (*App, error)
	AppsRouterLogs(ctx context.Context, name string, enable bool) (*App, error)
	AppsRouterDisableMultipartUpload(ctx context.Context, name string) (*App, error)
	AppsRouterEnableMultipartUpload(ctx context.Context, name string) (*App, error)
}

var _ AppsService = (*Client)(nil)

type ContainerType struct {
	AppID   string `json:"app_id"`
	Name    string `json:"name"`
	Amount  int    `json:"amount"`
	Command string `json:"command"`
	Size    string `json:"size"`
}

type ContainerStat struct {
	ID                 string `json:"id"`
	CPUUsage           int    `json:"cpu_usage"`
	MemoryUsage        int64  `json:"memory_usage"`
	SwapUsage          int64  `json:"swap_usage"`
	MemoryLimit        int64  `json:"memory_limit"`
	SwapLimit          int64  `json:"swap_limit"`
	HighestMemoryUsage int64  `json:"highest_memory_usage"`
	HighestSwapUsage   int64  `json:"highest_swap_usage"`
}

type AppStatsRes struct {
	Stats []*ContainerStat `json:"stats"`
}

type AppsScaleParams struct {
	Containers []ContainerType `json:"containers"`
}

type AppsPsRes struct {
	Containers []Container `json:"containers"`
}

type AppsContainerTypesRes struct {
	Containers []ContainerType `json:"containers"`
}

type AppsCreateOpts struct {
	Name        string `json:"name"`
	ParentApp   string `json:"parent_id,omitempty"`
	StackID     string `json:"stack_id,omitempty"`
	ProjectID   string `json:"project_id,omitempty"`
	HDSResource bool   `json:"hds_resource,omitempty"`
}

type AppFirewallRule struct {
	ID    string `json:"id"`
	AppID string `json:"app_id"`
	CIDR  string `json:"cidr"`
	Label string `json:"label"`
}

type AppFirewallRuleParams struct {
	CIDR  string `json:"cidr,omitempty"`
	Label string `json:"label"`
}

type AppFirewallRuleCreateParamsPayload struct {
	Rule AppFirewallRuleParams `json:"firewall_rule"`
}

type AppResponse struct {
	App *App `json:"app"`
}

type AppFirewallRuleResponse struct {
	Rule *AppFirewallRule `json:"firewall_rule"`
}

type AppFirewallRulesResponse struct {
	Rules []AppFirewallRule `json:"firewall_rules"`
}

type AppsRestartParams struct {
	Scope []string `json:"scope"`
}

type AppLinks struct {
	DeploymentsStream string `json:"deployments_stream"`
}

type App struct {
	ID                           string             `json:"id"`
	Name                         string             `json:"name"`
	Region                       string             `json:"region"`
	Owner                        Owner              `json:"owner"`
	GitURL                       string             `json:"git_url"`
	URL                          string             `json:"url"`
	BaseURL                      string             `json:"base_url"`
	Status                       AppStatus          `json:"status"`
	LastDeployedAt               *time.Time         `json:"last_deployed_at"`
	LastDeployedBy               string             `json:"last_deployed_by"`
	CreatedAt                    *time.Time         `json:"created_at"`
	UpdatedAt                    *time.Time         `json:"updated_at"`
	Links                        *AppLinks          `json:"links"`
	StackID                      string             `json:"stack_id"`
	StickySession                bool               `json:"sticky_session"`
	ForceHTTPS                   bool               `json:"force_https"`
	RouterLogs                   bool               `json:"router_logs"`
	RouterDisableMultipartUpload bool               `json:"router_disable_multipart_upload"`
	DataAccessConsent            *DataAccessConsent `json:"data_access_consent,omitempty"`
	Flags                        map[string]bool    `json:"flags"`
	Limits                       map[string]any     `json:"limits"`
	HDSResource                  bool               `json:"hds_resource"`
	PrivateNetworksIDs           []string           `json:"private_networks_ids"`
	Project                      appProject         `json:"project"`
}

// appProject is a partial copy of the type `Project` in `projects.go`
// This is required because the API doesn't fill the entire object in the scope of applications.
type appProject struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	OrganizationID string `json:"organization_id"`
}

// ProjectSlug returns a unique identifier for a project, under the format <ownerUsername>/<projectName>.
func (app App) ProjectSlug() string {
	return fmt.Sprintf("%s/%s", app.Owner.Username, app.Project.Name)
}

func (app App) String() string {
	return app.Name
}

// AppsList lists the apps of the user's personal scope.
func (c *Client) AppsList(ctx context.Context) ([]*App, error) {
	return c.appsList(ctx, nil)
}

// AppsListByOrganization lists the apps of the organization identified by its UUID.
func (c *Client) AppsListByOrganization(ctx context.Context, organizationID string) ([]*App, error) {
	params := map[string]string{"organization_id": organizationID}
	return c.appsList(ctx, params)
}

func (c *Client) appsList(ctx context.Context, params any) ([]*App, error) {
	appsMap := map[string][]*App{}

	req := &httpclient.APIRequest{
		Endpoint: "/apps",
		Params:   params,
	}

	err := c.ScalingoAPI().DoRequest(ctx, req, &appsMap)
	if err != nil {
		return []*App{}, errors.Wrap(ctx, err, "list apps")
	}
	return appsMap["apps"], nil
}

func (c *Client) AppsShow(ctx context.Context, appName string) (*App, error) {
	var appMap map[string]*App
	req := &httpclient.APIRequest{
		Endpoint: "/apps/" + appName,
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &appMap)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "show app")
	}

	return appMap["app"], nil
}

func (c *Client) AppsDestroy(ctx context.Context, name string, currentName string) error {
	req := &httpclient.APIRequest{
		Method:   http.MethodDelete,
		Endpoint: "/apps/" + name,
		Expected: httpclient.Statuses{http.StatusNoContent},
		Params: map[string]any{
			"current_name": currentName,
		},
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, nil)
	if err != nil {
		return err
	}

	return nil
}

func (c *Client) AppsRename(ctx context.Context, name string, newName string) (*App, error) {
	var appRes *AppResponse
	req := &httpclient.APIRequest{
		Method:   http.MethodPost,
		Endpoint: "/apps/" + name + "/rename",
		Expected: httpclient.Statuses{http.StatusOK},
		Params: map[string]any{
			"current_name": name,
			"new_name":     newName,
		},
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &appRes)
	if err != nil {
		return nil, err
	}

	return appRes.App, nil
}

func (c *Client) AppsTransfer(ctx context.Context, name string, email string) (*App, error) {
	var appRes *AppResponse
	req := &httpclient.APIRequest{
		Method:   http.MethodPatch,
		Endpoint: "/apps/" + name,
		Expected: httpclient.Statuses{http.StatusOK},
		Params: map[string]any{
			"app": map[string]string{
				"owner": email,
			},
		},
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &appRes)
	if err != nil {
		return nil, err
	}

	return appRes.App, nil
}

func (c *Client) AppsSetStack(ctx context.Context, app string, stackID string) (*App, error) {
	req := &httpclient.APIRequest{
		Method:   http.MethodPatch,
		Endpoint: "/apps/" + app,
		Expected: httpclient.Statuses{http.StatusOK},
		Params: map[string]any{
			"app": map[string]string{
				"stack_id": stackID,
			},
		},
	}

	var appRes AppResponse
	err := c.ScalingoAPI().DoRequest(ctx, req, &appRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "request Scalingo API")
	}

	return appRes.App, nil
}

// AppsRestart order the restart of the given application containers, limited by the given scope.
// It returns an operation URL to track its progress.
func (c *Client) AppsRestart(ctx context.Context, app string, scope *AppsRestartParams) (string, error) {
	req := &httpclient.APIRequest{
		Method:   http.MethodPost,
		Endpoint: "/apps/" + app + "/restart",
		Expected: httpclient.Statuses{http.StatusAccepted},
		Params:   scope,
	}

	res, err := c.ScalingoAPI().Do(ctx, req)
	if err != nil {
		return "", errors.Wrap(ctx, err, "request Scalingo API to restart the application")
	}
	defer res.Body.Close()

	return res.Header.Get("Location"), nil
}

func (c *Client) AppsCreate(ctx context.Context, opts AppsCreateOpts) (*App, error) {
	var appRes *AppResponse
	req := &httpclient.APIRequest{
		Method:   http.MethodPost,
		Endpoint: "/apps",
		Expected: httpclient.Statuses{http.StatusCreated},
		Params:   map[string]any{"app": opts},
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &appRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "create app")
	}
	return appRes.App, nil
}

func (c *Client) AppsStats(ctx context.Context, app string) (*AppStatsRes, error) {
	var stats AppStatsRes
	req := &httpclient.APIRequest{
		Endpoint: "/apps/" + app + "/stats",
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &stats)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "get app stats")
	}
	return &stats, nil
}

func (c *Client) AppsContainersPs(ctx context.Context, app string) ([]Container, error) {
	var containersRes AppsPsRes
	req := &httpclient.APIRequest{
		Endpoint: "/apps/" + app + "/ps",
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &containersRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "execute the GET request to list containers")
	}

	return containersRes.Containers, nil
}

func (c *Client) AppsContainerTypes(ctx context.Context, app string) ([]ContainerType, error) {
	var containerTypesRes AppsContainerTypesRes
	req := &httpclient.APIRequest{
		Endpoint: "/apps/" + app + "/containers",
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &containerTypesRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "execute the GET request to list container types")
	}

	return containerTypesRes.Containers, nil
}

type ScaleRes struct {
	Containers []ContainerType `json:"containers"`
}

// AppsScale scales an app and returns the updated containers and the operation URL when scaling is processed asynchronously.
func (c *Client) AppsScale(ctx context.Context, app string, params *AppsScaleParams) ([]ContainerType, string, error) {
	req := &httpclient.APIRequest{
		Method:   http.MethodPost,
		Endpoint: "/apps/" + app + "/scale",
		Params:   params,
		// Return "http.StatusOK OK" if app is scaled before deployment.
		// Otherwise async job is triggered, it's "http.StatusAccepted Accepted".
		Expected: httpclient.Statuses{http.StatusOK, http.StatusAccepted},
	}
	res, err := c.ScalingoAPI().Do(ctx, req)
	if err != nil {
		return nil, "", errors.Wrap(ctx, err, "request Scalingo API to scale the application")
	}
	defer res.Body.Close()

	var scaleRes ScaleRes
	err = json.NewDecoder(res.Body).Decode(&scaleRes)
	if err != nil {
		return nil, "", errors.Wrapf(ctx, err, "decode API response to scale request")
	}

	return scaleRes.Containers, res.Header.Get("Location"), nil
}

func (c *Client) AppsForceHTTPS(ctx context.Context, name string, enable bool) (*App, error) {
	return c.appsUpdate(ctx, name, map[string]any{
		"force_https": enable,
	})
}

func (c *Client) AppsFirewallRulesList(ctx context.Context, name string) ([]AppFirewallRule, error) {
	var rulesRes AppFirewallRulesResponse
	req := &httpclient.APIRequest{
		Endpoint: "/apps/" + name + "/firewall_rules",
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &rulesRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "list app firewall rules")
	}

	return rulesRes.Rules, nil
}

func (c *Client) AppsFirewallRuleShow(ctx context.Context, name string, ruleID string) (*AppFirewallRule, error) {
	var ruleRes AppFirewallRuleResponse
	req := &httpclient.APIRequest{
		Endpoint: "/apps/" + name + "/firewall_rules/" + ruleID,
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &ruleRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "show app firewall rule")
	}

	return ruleRes.Rule, nil
}

func (c *Client) AppsFirewallRuleCreate(ctx context.Context, name string, params AppFirewallRuleParams) (*AppFirewallRule, error) {
	var ruleRes AppFirewallRuleResponse
	req := &httpclient.APIRequest{
		Method:   http.MethodPost,
		Endpoint: "/apps/" + name + "/firewall_rules",
		Expected: httpclient.Statuses{http.StatusCreated, http.StatusOK},
		Params:   AppFirewallRuleCreateParamsPayload{Rule: params},
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &ruleRes)
	if err != nil {
		return nil, errors.Wrap(ctx, err, "create app firewall rule")
	}

	return ruleRes.Rule, nil
}

func (c *Client) AppsFirewallRuleDelete(ctx context.Context, name string, ruleID string) error {
	req := &httpclient.APIRequest{
		Method:   http.MethodDelete,
		Endpoint: "/apps/" + name + "/firewall_rules/" + ruleID,
		Expected: httpclient.Statuses{http.StatusNoContent},
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, nil)
	if err != nil {
		return errors.Wrap(ctx, err, "delete app firewall rule")
	}

	return nil
}

func (c *Client) AppsRouterLogs(ctx context.Context, name string, enable bool) (*App, error) {
	return c.appsUpdate(ctx, name, map[string]any{
		"router_logs": enable,
	})
}

// AppsRouterDisableMultipartUpload makes the router refuse requests with a multipart body for the given application.
func (c *Client) AppsRouterDisableMultipartUpload(ctx context.Context, name string) (*App, error) {
	return c.appsUpdate(ctx, name, map[string]any{
		"router_disable_multipart_upload": true,
	})
}

// AppsRouterEnableMultipartUpload makes the router accept requests with a multipart body for the given application.
func (c *Client) AppsRouterEnableMultipartUpload(ctx context.Context, name string) (*App, error) {
	return c.appsUpdate(ctx, name, map[string]any{
		"router_disable_multipart_upload": false,
	})
}

func (c *Client) AppsStickySession(ctx context.Context, name string, enable bool) (*App, error) {
	return c.appsUpdate(ctx, name, map[string]any{
		"sticky_session": enable,
	})
}

func (c *Client) AppsSetProject(ctx context.Context, name string, projectID string) (*App, error) {
	return c.appsUpdate(ctx, name, map[string]any{
		"project_id": projectID,
	})
}

func (c *Client) appsUpdate(ctx context.Context, name string, params map[string]any) (*App, error) {
	var appRes *AppResponse
	req := &httpclient.APIRequest{
		Method:   http.MethodPut,
		Endpoint: "/apps/" + name,
		Expected: httpclient.Statuses{http.StatusOK},
		Params:   params,
	}
	err := c.ScalingoAPI().DoRequest(ctx, req, &appRes)
	if err != nil {
		return nil, err
	}

	return appRes.App, nil
}
