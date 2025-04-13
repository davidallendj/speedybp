package cmd

import (
	"os"

	"github.com/davidallendj/speedybp/internal/config"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
	"gopkg.in/yaml.v2"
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
		defaultConfig, err := yaml.Marshal(config.New())
		if err != nil {
			log.Error().Err(err).Msg("failed to marshal default config")
			return
		}
		for _, path := range args {
			os.WriteFile(path, defaultConfig, 0o766)
		}
	},
}

func init() {
	rootCmd.AddCommand(configCmd)
}
