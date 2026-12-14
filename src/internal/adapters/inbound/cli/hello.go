package cli

import (
	"fmt"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/spf13/cobra"
)

func newHelloCommand(query inbound.HelloQuery) *cobra.Command {
	return &cobra.Command{
		Use:   "hello",
		Short: "Print the DiscreetFS greeting",
		Args:  noArgs,
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprintln(cmd.OutOrStdout(), query.Hello())
			return err
		},
	}
}
