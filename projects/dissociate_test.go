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

func TestDissociateOrganization(t *testing.T) {
	forbiddenErr := &httpclient.RequestFailedError{
		Code:     http.StatusForbidden,
		APIError: httpclient.ForbiddenError{Err: "you are not allowed to manage projects in this organization"},
	}

	tests := map[string]struct {
		expectations       func(ctx context.Context, client *scalingomock.MockProjectsService)
		expected           scalingo.Project
		expectedError      string
		expectedErrorCause error
	}{
		"it moves the project back to the personal account of its owner": {
			expectations: func(ctx context.Context, client *scalingomock.MockProjectsService) {
				client.EXPECT().ProjectDissociateOrganization(ctx, "prj-1").
					Return(scalingo.Project{ID: "prj-1", Name: "my-project"}, nil)
			},
			expected: scalingo.Project{ID: "prj-1", Name: "my-project"},
		},
		"it returns the API error": {
			expectations: func(ctx context.Context, client *scalingomock.MockProjectsService) {
				client.EXPECT().ProjectDissociateOrganization(ctx, "prj-1").Return(scalingo.Project{}, forbiddenErr)
			},
			expectedError:      "move project prj-1 back to the personal account of its owner",
			expectedErrorCause: forbiddenErr,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			client := scalingomock.NewMockProjectsService(gomock.NewController(t))
			test.expectations(ctx, client)

			project, err := dissociateOrganization(ctx, client, "prj-1")

			if test.expectedError != "" {
				require.ErrorContains(t, err, test.expectedError)
				require.ErrorIs(t, err, test.expectedErrorCause)
				assert.Equal(t, scalingo.Project{}, project)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expected, project)
		})
	}
}
