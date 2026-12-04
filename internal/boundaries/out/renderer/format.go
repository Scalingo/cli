package renderer

import (
	"github.com/urfave/cli/v3"
)

type Format string

const (
	FormatJSON  Format = "json"
	FormatTable Format = "table"
)

var FlagFormat = &cli.StringFlag{
	Name:  "format",
	Value: string(FormatTable),
	Usage: "[" + string(FormatJSON) + "|" + string(FormatTable) + "]",
}
