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

const (
	appName        = "my-app"
	organizationID = "org-11111111-2222-4333-8444-555555555555"
)

func newApp(organizationID string) *scalingo.App {
	app := &scalingo.App{ID: "app-1", Name: appName}
	app.Project.OrganizationID = organizationID
	return app
}

func TestAddCollaborator(t *testing.T) {
	alice := scalingo.CollaboratorCandidate{ID: "usr-1", Username: "alice", Email: "alice@example.com"}
	bob := scalingo.CollaboratorCandidate{ID: "usr-2", Username: "bob", Email: "bob@example.com"}
	apiErr := stderrors.New("API unavailable")

	tests := map[string]struct {
		params             scalingo.CollaboratorAddParams
		expectations       func(ctx context.Context, client *scalingomock.MockAPI)
		expected           scalingo.Collaborator
		expectedError      string
		expectedErrorCause error
	}{
		"it adds the organization member matching the email, whatever its case": {
			params: scalingo.CollaboratorAddParams{Email: "Bob@Example.com", IsLimited: true},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				gomock.InOrder(
					client.EXPECT().AppsShow(ctx, appName).Return(newApp(organizationID), nil),
					client.EXPECT().CollaboratorCandidatesList(ctx, appName).Return([]scalingo.CollaboratorCandidate{alice, bob}, nil),
					client.EXPECT().CollaboratorAdd(ctx, appName, scalingo.CollaboratorAddParams{UserID: bob.ID, IsLimited: true}).
						Return(scalingo.Collaborator{ID: "col-2", Email: bob.Email, Status: scalingo.CollaboratorStatusAccepted, IsLimited: true}, nil),
				)
			},
			expected: scalingo.Collaborator{ID: "col-2", Email: bob.Email, Status: scalingo.CollaboratorStatusAccepted, IsLimited: true},
		},
		"it does not add anyone when no organization member matches the email": {
			params: scalingo.CollaboratorAddParams{Email: "carol@example.com"},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(organizationID), nil)
				client.EXPECT().CollaboratorCandidatesList(ctx, appName).Return([]scalingo.CollaboratorCandidate{alice, bob}, nil)
			},
			expectedError: "carol@example.com cannot be added to my-app: not an eligible member of its organization, or already a collaborator",
		},
		"it invites by email on a personal app without listing candidates": {
			params: scalingo.CollaboratorAddParams{Email: "carol@example.com"},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(""), nil)
				client.EXPECT().CollaboratorAdd(ctx, appName, scalingo.CollaboratorAddParams{Email: "carol@example.com"}).
					Return(scalingo.Collaborator{ID: "col-3", Email: "carol@example.com", Status: scalingo.CollaboratorStatusPending}, nil)
			},
			expected: scalingo.Collaborator{ID: "col-3", Email: "carol@example.com", Status: scalingo.CollaboratorStatusPending},
		},
		"it invites a limited collaborator by email on a personal app": {
			params: scalingo.CollaboratorAddParams{Email: "carol@example.com", IsLimited: true},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(""), nil)
				client.EXPECT().CollaboratorAdd(ctx, appName, scalingo.CollaboratorAddParams{Email: "carol@example.com", IsLimited: true}).
					Return(scalingo.Collaborator{ID: "col-4", Email: "carol@example.com", Status: scalingo.CollaboratorStatusPending, IsLimited: true}, nil)
			},
			expected: scalingo.Collaborator{ID: "col-4", Email: "carol@example.com", Status: scalingo.CollaboratorStatusPending, IsLimited: true},
		},
		"it returns the error when the app cannot be fetched": {
			params: scalingo.CollaboratorAddParams{Email: bob.Email},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(nil, apiErr)
			},
			expectedErrorCause: apiErr,
		},
		"it returns the error when the candidates cannot be listed": {
			params: scalingo.CollaboratorAddParams{Email: bob.Email},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(organizationID), nil)
				client.EXPECT().CollaboratorCandidatesList(ctx, appName).Return(nil, apiErr)
			},
			expectedErrorCause: apiErr,
		},
		"it returns the error when the API refuses to add the organization member": {
			params: scalingo.CollaboratorAddParams{Email: bob.Email},
			expectations: func(ctx context.Context, client *scalingomock.MockAPI) {
				client.EXPECT().AppsShow(ctx, appName).Return(newApp(organizationID), nil)
				client.EXPECT().CollaboratorCandidatesList(ctx, appName).Return([]scalingo.CollaboratorCandidate{bob}, nil)
				client.EXPECT().CollaboratorAdd(ctx, appName, scalingo.CollaboratorAddParams{UserID: bob.ID}).Return(scalingo.Collaborator{}, apiErr)
			},
			expectedErrorCause: apiErr,
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			client := scalingomock.NewMockAPI(gomock.NewController(t))
			test.expectations(ctx, client)

			collaborator, err := addCollaborator(ctx, client, appName, test.params)

			if test.expectedError != "" || test.expectedErrorCause != nil {
				require.Error(t, err)
				if test.expectedError != "" {
					require.ErrorContains(t, err, test.expectedError)
				}
				if test.expectedErrorCause != nil {
					require.ErrorIs(t, err, test.expectedErrorCause)
				}
				assert.Equal(t, scalingo.Collaborator{}, collaborator)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, test.expected, collaborator)
		})
	}
}
