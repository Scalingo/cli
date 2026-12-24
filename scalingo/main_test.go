package main

import (
	"context"
	"io"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestDefaultActionUnknownCommand(t *testing.T) {
	for _, tc := range []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "no command", args: []string{"scalingo"}},
		{name: "known command", args: []string{"scalingo", "known"}},
		{name: "unknown command", args: []string{"scalingo", "whatever"}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			app := &cli.Command{
				Name: "scalingo", Action: defaultAction, Writer: io.Discard, ErrWriter: io.Discard,
				Commands: []*cli.Command{{Name: "known", Action: func(context.Context, *cli.Command) error { return nil }}},
			}
			err := app.Run(context.Background(), tc.args)
			if (err != nil) != tc.wantErr {
				t.Fatalf("Run() error = %v, want error %v", err, tc.wantErr)
			}
		})
	}
}
