package cmd

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"

	"github.com/davidallendj/speedybp/internal/server"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var (
	host string
)

var serveCmd = &cobra.Command{
	Use:     "serve",
	Short:   "Start listening for clients",
	Example: "speedybp serve --host https://blog.example.com",
	Run: func(cmd *cobra.Command, args []string) {
		// show config as JSON and generators if verbose
		if verbose {
			b, err := json.MarshalIndent(conf, "", "\t")
			if err != nil {
				log.Error().Err(err).Msg("failed to marshal config")
				os.Exit(1)
			}
			fmt.Printf("%v\n", string(b))
		}

		if host != "" {
			conf.Server.Host = host
		}

		// start the server and listen for client requests
		var (
			s   = server.New(&conf)
			err = s.Serve()
		)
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
	serveCmd.Flags().StringVar(&host, "host", "localhost:5555", "set the listening host[:port]")
	rootCmd.AddCommand(serveCmd)
}
