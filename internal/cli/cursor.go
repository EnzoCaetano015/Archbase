package cli

import (
	"errors"
	"os"
	"os/signal"

	"github.com/EnzoCaetano015/Archbase/internal/cursor"
	"github.com/spf13/cobra"
)

func newCursorCommand(options *RegistryOptions, version string) *cobra.Command {
	return &cobra.Command{Use: "cursor", Short: "Start the dedicated Cursor Agent MCP server over stdio", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if options.ProjectRoot == "" {
				return errors.New("Cursor Agent requires --project-root")
			}
			ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer cancel()
			return cursor.Run(ctx, options.ProjectRoot, version)
		}}
}
