package cmd

import (
	"errors"
	"net/http"
	"os"

	"git.towk2.me/towk/speedybp/internal/server"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:   "serve [root_path]",
	Short: "Start listening for clients",
	Args:  cobra.MaximumNArgs(1),
	Example: `
  // start the server by specifying host and config path using the current directory
  speedybp serve --host https://blog.example.com -c config.yaml

  // use default host and initialize server at specified path
  speedybp serve -c config.yaml --init
`,
	Run: func(cmd *cobra.Command, args []string) {
		// start the server and listen for client requests
		var (
			host, _ = cmd.Flags().GetString("host")

			service = server.New(host)
			err     error
		)

		// set the server's root path is argument is provided
		if len(args) > 0 {
			service.RootPath = args[0]
		}

		// start the server
		err = service.Serve()
		if errors.Is(err, http.ErrServerClosed) {
			if verbose {
				log.Info().Msg("server closed")
			}
		} else if err != nil {
			log.Error().Err(err).Msg("failed to start server")
			os.Exit(1)
		}
	},
}

func init() {
	serveCmd.Flags().String("host", "localhost:5555", "set the listening host[:port]")
	serveCmd.Flags().Bool("init", false, "initialize the server at path")
	serveCmd.Flags().Bool("no-disk", false, "store server files in memory instead of disk")

	rootCmd.AddCommand(serveCmd)
}
