package cmd

import (
	"os"

	"git.towk2.me/towk/speedybp/internal/server"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var configCmd = &cobra.Command{
	Use:     "config",
	Example: "speedybp config > config.yaml",
	Short:   "Generate a default config file at the specifed paths.",
	PreRun: func(cmd *cobra.Command, args []string) {
		if len(os.Args) < 1 {
			log.Error().Msg("requires at least one path argument")
			os.Exit(1)
		}
	},
	Run: func(cmd *cobra.Command, args []string) {
		// generate a default config at paths
		for _, path := range args {
			os.WriteFile(path, []byte(server.FILE_DEFAULT_CONFIG), 0o766)
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
