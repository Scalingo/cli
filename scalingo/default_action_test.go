package main

import (
	"bytes"
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestUnknownCommandHelp(t *testing.T) {
	for _, name := range []string{"homext", "addimin"} {
		t.Run(name, func(t *testing.T) {
			var out bytes.Buffer
			app := &cli.Command{
				Name:      "scalingo",
				Usage:     "Manage apps",
				Writer:    &out,
				ErrWriter: &out,
				Action:    defaultAction,
				Commands:  []*cli.Command{{Name: "env"}, {Name: "addons"}},
			}

			err := app.Run(t.Context(), []string{"scalingo", name, "env"})
			require.NoError(t, err)
			require.Contains(t, out.String(), "Manage apps")
		})
	}
}
