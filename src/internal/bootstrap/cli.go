package bootstrap

import (
	"errors"
	"fmt"
	"io"
	"log/slog"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/cli"
	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/tui"
	"github.com/guesant/discreet-fs/src/internal/application/queries"
)

func Execute(args []string, input io.Reader, output, diagnostics io.Writer) int {
	logger := slog.New(slog.NewTextHandler(diagnostics, nil))
	query := queries.HelloHandler{}
	command := cli.New(query, func(input io.Reader, output io.Writer) error {
		return tui.Run(query, input, output)
	})
	command.SetArgs(args)
	command.SetIn(input)
	command.SetOut(output)
	command.SetErr(diagnostics)

	err := command.Execute()
	if err == nil {
		return 0
	}
	var usage *cli.UsageError
	if errors.As(err, &usage) {
		fmt.Fprintln(diagnostics, usage)
		return 2
	}
	// Adapter errors can contain local paths. Report a fixed message at this boundary.
	logger.Error("terminal command failed")
	return 1
}
