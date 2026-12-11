package projects

import (
	"context"
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/Scalingo/go-scalingo/v11"
	httpclient "github.com/Scalingo/go-scalingo/v11/http"
	"github.com/Scalingo/go-scalingo/v11/scalingomock"
)

func TestAssociateOrganization(t *testing.T) {
	other := scalingo.Organization{ID: "org-other", Slug: "other-org"}
	myOrg := scalingo.Organization{ID: "org-11111111-2222-4333-8444-555555555555", Slug: "my-org-1"}

	forbiddenErr := &httpclient.RequestFailedError{
		Code:     http.StatusForbidden,
		APIError: httpclient.ForbiddenError{Err: "you are not allowed to manage projects in this organization"},
	}

	tests := map[string]struct {
		organizationSlug   string
		expectations       func(ctx context.Context, client *scalingomock.MockAPI)
		expected           scalingo.Project
		expectedError      string
		expectedErrorCause error
	}{
		"it associates the project to the organization matching the slug": {
			organizationSlug: myOrg.Slug,
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				gomock.InOrder(
					client.EXPECT().OrganizationsList(ctx).Return([]scalingo.Organization{other, myOrg}, nil),
					client.EXPECT().ProjectAssociateOrganization(ctx, "prj-1", myOrg.ID).
						Return(scalingo.Project{ID: "prj-1", Name: "my-project", OrganizationID: myOrg.ID}, nil),
				)
			},
			expected: scalingo.Project{ID: "prj-1", Name: "my-project", OrganizationID: myOrg.ID},
		},
		"it does not associate the project when no organization matches the slug": {
			organizationSlug: "unknown-org",
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().OrganizationsList(ctx).Return([]scalingo.Organization{other, myOrg}, nil)
			},
			expectedError: `organization "unknown-org" not found`,
		},
		"it returns the API error": {
			organizationSlug: myOrg.Slug,
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().OrganizationsList(ctx).Return([]scalingo.Organization{myOrg}, nil)
				client.EXPECT().ProjectAssociateOrganization(ctx, "prj-1", myOrg.ID).
					Return(scalingo.Project{}, forbiddenErr)
			},
			expectedError:      "move project prj-1 into organization my-org-1",
			expectedErrorCause: forbiddenErr,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			client := scalingomock.NewMockAPI(gomock.NewController(t))
			test.expectations(ctx, client)

			project, err := associateOrganization(ctx, client, "prj-1", test.organizationSlug)

			if test.expectedError != "" {
				require.ErrorContains(t, err, test.expectedError)
				if test.expectedErrorCause != nil {
					require.ErrorIs(t, err, test.expectedErrorCause)
				}
				assert.Equal(t, scalingo.Project{}, project)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expected, project)
		})
	}
}
