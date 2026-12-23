package collaborators

import (
	"context"
	stderrors "errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"go.uber.org/mock/gomock"

	"github.com/Scalingo/go-scalingo/v11"
	"github.com/Scalingo/go-scalingo/v11/scalingomock"
)

func TestListCandidates(t *testing.T) {
	candidates := []scalingo.CollaboratorCandidate{
		{ID: "usr-1", Username: "alice", Email: "alice@example.com"},
		{ID: "usr-2", Username: "bob", Email: "bob@example.com"},
	}
	apiErr := stderrors.New("API unavailable")

	tests := map[string]struct {
		expectations       func(ctx context.Context, client *scalingomock.MockAPI)
		expected           []scalingo.CollaboratorCandidate
		expectedError      string
		expectedErrorCause error
	}{
		"it lists the candidates of an organization app": {
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				gomock.InOrder(
					client.EXPECT().AppsShow(ctx, appName).Return(newApp(organizationID), nil),
					client.EXPECT().CollaboratorCandidatesList(ctx, appName).Return(candidates, nil),
				)
			},
			expected: candidates,
		},
		"it refuses to list candidates of a personal app": {
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(""), nil)
			},
			expectedError: "my-app does not belong to an organization",
		},
		"it returns the error when the app cannot be fetched": {
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(nil, apiErr)
			},
			expectedErrorCause: apiErr,
		},
		"it returns the error when the candidates cannot be listed": {
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(organizationID), nil)
				client.EXPECT().CollaboratorCandidatesList(ctx, appName).Return(nil, apiErr)
			},
			expectedErrorCause: apiErr,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			client := scalingomock.NewMockAPI(gomock.NewController(t))
			test.expectations(ctx, client)

			result, err := listCandidates(ctx, client, appName)

			if test.expectedError != "" || test.expectedErrorCause != nil {
				require.Error(t, err)
				if test.expectedError != "" {
					require.ErrorContains(t, err, test.expectedError)
				}
				if test.expectedErrorCause != nil {
					require.ErrorIs(t, err, test.expectedErrorCause)
				}
				assert.Nil(t, result)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expected, result)
		})
	}
}
