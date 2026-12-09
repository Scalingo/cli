package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestProjectsAddCommand(t *testing.T) {
	tests := map[string]struct {
		args          []string
		expectedError string
		expectedHelp  bool
	}{
		"it rejects an empty organization slug": {
			args:          []string{"--org=", "my-project"},
			expectedError: "--org expects an organization slug",
			expectedHelp:  true,
		},
		"it rejects --default with --org": {
			args:          []string{"--org", "my-org-1", "--default", "my-project"},
			expectedError: "--default can only be used when creating a personal project",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			command := projectsAddCommand
			command.Flags = cloneProjectsFlags(t, command.Flags)
			app := cli.Command{
				Name:      "scalingo",
				Commands:  []*cli.Command{&command},
				Writer:    &output,
				ErrWriter: &output,
			}

			err := app.Run(t.Context(), append([]string{"scalingo", "projects-add"}, test.args...))

			require.EqualError(t, err, test.expectedError)
			if test.expectedHelp {
				assert.Contains(t, output.String(), "project-name")
				assert.Contains(t, output.String(), "--org")
			}
		})
	}
}

func TestProjectsUpdateCommand(t *testing.T) {
	tests := map[string]struct {
		args          []string
		expectedError string
		expectedHelp  bool
	}{
		"it rejects an empty organization slug": {
			args:          []string{"--organization=", "prj-1"},
			expectedError: "--organization expects an organization slug",
			expectedHelp:  true,
		},
		"it rejects --name with --organization": {
			args:          []string{"--organization", "my-org-1", "--name", "new-name", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined with --name or --default",
		},
		"it rejects --default with --organization": {
			args:          []string{"--organization", "my-org-1", "--default", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined with --name or --default",
		},
		"it rejects --name with --no-organization": {
			args:          []string{"--no-organization", "--name", "new-name", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined with --name or --default",
		},
		"it rejects --default with --no-organization": {
			args:          []string{"--no-organization", "--default", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined with --name or --default",
		},
		"it rejects --organization with --no-organization": {
			args:          []string{"--organization", "my-org-1", "--no-organization", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined",
		},
		"it rejects --organization with --no-organization set to false": {
			args:          []string{"--organization", "my-org-1", "--no-organization=false", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined",
		},
		"it rejects --organization with --default set to false": {
			args:          []string{"--organization", "my-org-1", "--default=false", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined with --name or --default",
		},
		"it rejects --organization with an empty --name": {
			args:          []string{"--organization", "my-org-1", "--name=", "prj-1"},
			expectedError: "--organization and --no-organization cannot be combined with --name or --default",
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			command := projectsUpdateCommand
			command.Flags = cloneProjectsFlags(t, command.Flags)
			app := cli.Command{
				Name:      "scalingo",
				Commands:  []*cli.Command{&command},
				Writer:    &output,
				ErrWriter: &output,
			}

			err := app.Run(t.Context(), append([]string{"scalingo", "projects-update"}, test.args...))

			require.EqualError(t, err, test.expectedError)
			if test.expectedHelp {
				assert.Contains(t, output.String(), "project-id")
				assert.Contains(t, output.String(), "--organization")
			}
		})
	}
}

// cloneProjectsFlags gives each test pristine flags: a flag remembers that it was set across runs.
func cloneProjectsFlags(t *testing.T, flags []cli.Flag) []cli.Flag {
	t.Helper()

	cloned := make([]cli.Flag, 0, len(flags))
	for _, flag := range flags {
		switch f := flag.(type) {
		case *cli.StringFlag:
			clone := *f
			cloned = append(cloned, &clone)
		case *cli.BoolFlag:
			clone := *f
			cloned = append(cloned, &clone)
		default:
			t.Fatalf("cloneProjectsFlags(%T): unsupported flag type", flag)
		}
	}

	return cloned
}
