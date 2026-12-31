package cli

import (
	"errors"
	"os"
	"os/signal"

	"github.com/EnzoCaetano015/Archbase/internal/providers/cursor"
	"github.com/spf13/cobra"
)

func newCursorCommand(options *RegistryOptions, version string) *cobra.Command {
	var plugin bool
	command := &cobra.Command{Use: "cursor", Short: "Start the dedicated Cursor Agent MCP server over stdio", Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			if options.ProjectRoot == "" && !plugin {
				//lint:ignore ST1005 User-facing validation message preserved for compatibility.
				return errors.New("Cursor Agent requires --project-root")
			}
			ctx, cancel := signal.NotifyContext(cmd.Context(), os.Interrupt)
			defer cancel()
			return cursor.Run(ctx, options.ProjectRoot, version, plugin)
		}}
	command.Flags().BoolVar(&plugin, "plugin", false, "Require the Cursor workspace hook on each tool call and enable local alerts")
	return command
}
