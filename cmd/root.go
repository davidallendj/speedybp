package cmd

import (
	"fmt"
	"os"

	logger "git.towk2.me/towk/speedybp/internal/log"
	"git.towk2.me/towk/speedybp/internal/server"
	"github.com/OpenCHAMI/configurator/pkg/util"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var (
	configPath string
	cacertPath string
	verbose    bool
	logFile    string
	logLevel   logger.LogLevel = logger.INFO
)

var rootCmd = &cobra.Command{
	Use: "speedybp",
	Example: `
  // start the service
  speedybp server example/server
`,
	Short: "Service to manage and render blog content. Convert markdown to HTML.",
	Long: `
Service to manage and render markdown blog content. See 'blog-serve(1)' command
to use the server component and 'blog-*(1)' documentation on using the client. 
`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			cmd.Help()
			os.Exit(0)
		}
		log.Debug().
			Any("args", cmd.Flags()).
			Msg("")
	},
	PostRun: func(cmd *cobra.Command, args []string) {
		log.Debug().Msg("closing log file")
		err := logger.LogFile.Close()
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to close log file")
		}
	},
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	cobra.OnInitialize(InitializeConfig, InitializeLogger)

	rootCmd.PersistentFlags().VarP(&logLevel, "log-level", "l", "Set the logger log-level (debug|info|warn|error|trace|disabled)")
	rootCmd.PersistentFlags().StringVar(&logFile, "log-file", "", "Set the path to store a log file")
	rootCmd.PersistentFlags().StringVarP(&configPath, "config", "c", "", "set the config path")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "set to enable verbose output")
	rootCmd.PersistentFlags().StringVar(&cacertPath, "cacert", "", "path to CA cert. (defaults to system CAs)")
}

func InitializeConfig() {

	// empty from not being set
	if configPath != "" {
		exists, err := util.PathExists(configPath)
		if err != nil {
			log.Error().
				Err(err).Str("path", configPath).
				Msg("failed to load config")
			os.Exit(1)
		} else if exists {
		} else {
			// show error and exit since a path was specified
			log.Error().
				Str("path", configPath).
				Msg("config file not found")
			os.Exit(1)
		}
	} else {
		// set to the default value and create a new one
		configPath = "./config.yaml"
		if err := os.WriteFile(configPath, []byte(server.FILE_DEFAULT_CONFIG), 0o644); err != nil {
			log.Error().
				Err(err).
				Str("path", configPath).
				Msg("failed to write config file")
		}
	}

	//
	// set environment variables to override config values
	//
}

func InitializeLogger() {
	// initialize the logger
	err := logger.InitWithLogLevel(logLevel, logFile)
	if err != nil {
		log.Error().Err(err).Msg("failed to initialize logger")
		os.Exit(1)
	}
}
