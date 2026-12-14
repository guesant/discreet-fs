package cli

import (
	"fmt"
	"io"
	"os"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

func New(query inbound.HelloQuery, runTUI func(io.Reader, io.Writer) error) *cobra.Command {
	root := &cobra.Command{
		Use:           "discreetfs",
		Short:         "DiscreetFS terminal interface",
		Args:          noArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, _ []string) error {
			input, inputOK := cmd.InOrStdin().(*os.File)
			output, outputOK := cmd.OutOrStdout().(*os.File)
			if !inputOK || !outputOK || !term.IsTerminal(int(input.Fd())) || !term.IsTerminal(int(output.Fd())) {
				return &UsageError{cause: fmt.Errorf("interactive terminal required; run discreetfs hello")}
			}
			return runTUI(input, output)
		},
	}
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error {
		return &UsageError{cause: err}
	})
	root.CompletionOptions.DisableDefaultCmd = true
	root.AddCommand(newHelloCommand(query))
	return root
}
