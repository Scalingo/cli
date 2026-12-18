package cmd

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestRevokeTokenCommand(t *testing.T) {
	tests := map[string][]string{
		"missing token ID": nil,
		"extra argument":   {"token-id", "extra"},
	}

	for name, args := range tests {
		t.Run(name, func(t *testing.T) {
			var output bytes.Buffer
			command := revokeTokenCommand
			app := cli.Command{
				Name:      "scalingo",
				Commands:  []*cli.Command{&command},
				Writer:    &output,
				ErrWriter: &output,
			}

			err := app.Run(t.Context(), append([]string{"scalingo", "tokens-revoke"}, args...))

			require.EqualError(t, err, "tokens-revoke expects exactly 1 argument: token-id")
			assert.Contains(t, output.String(), "USAGE:")
			assert.Contains(t, output.String(), "token-id")
		})
	}
}
