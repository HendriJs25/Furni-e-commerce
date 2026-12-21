package cmd

import (
	"fmt"
	"furni/internal/bootstrap"
	"furni/internal/config"

	"github.com/spf13/cobra"
)

var cfg *config.Config

var rootCmd = &cobra.Command{
	Use:   "furni",
	Short: "furni application",
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		var err error
		cfg, err = config.Load()
		if err != nil {
			return fmt.Errorf("failed to load config: %w", err)
		}

		bootstrap.SetupLogger(cfg.App)

		return nil
	},
}

func Execute() error {
	registerCommands()
	return rootCmd.Execute()
}

func registerCommands() {
	rootCmd.AddCommand(
		serveCmd,
		migrateCmd,
		seedCmd,
	)

	migrateCmd.AddCommand(
		migrateUpCmd,
		migrateDownCmd,
		migrateForceCmd,
		migrateVersionCmd,
	)
}
