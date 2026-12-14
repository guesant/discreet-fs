package cli

import "github.com/spf13/cobra"

// UsageError reports an invalid CLI invocation.
type UsageError struct {
	cause error
}

func (err *UsageError) Error() string { return err.cause.Error() }
func (err *UsageError) Unwrap() error { return err.cause }

func noArgs(cmd *cobra.Command, args []string) error {
	if err := cobra.NoArgs(cmd, args); err != nil {
		return &UsageError{cause: err}
	}
	return nil
}
