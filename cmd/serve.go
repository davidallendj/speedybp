package cmd

import (
	"errors"
	"fmt"
	"net/http"
	"os"

	"git.towk2.me/towk/speedybp/internal/server"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var serveCmd = &cobra.Command{
	Use:     "serve [root_path]",
	Short:   "Serve Markdown from a local blog folder",
	Args:    cobra.MaximumNArgs(1),
	Example: "speedybp serve ./my-blog --theme=themes/forest.css",
	PreRunE: func(cmd *cobra.Command, args []string) error {
		if cmd.Flags().Changed("theme") {
			if path, _ := cmd.Flags().GetString("theme"); path == "" {
				return fmt.Errorf("use --theme for theme.css or --theme=path/to/theme.css")
			}
		}
		return nil
	},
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
		service.StoreOnly, _ = cmd.Flags().GetBool("store-only")
		service.Stylesheet, _ = cmd.Flags().GetString("theme")
		service.NoPostSizeLimit, _ = cmd.Flags().GetBool("no-post-size-limit")
		if init, _ := cmd.Flags().GetBool("init"); init {
			if err := service.Init(); err != nil {
				log.Error().Err(err).Msg("failed to initialize data directory")
				os.Exit(1)
			}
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
	serveCmd.Flags().Bool("store-only", false, "serve only API-published posts; do not load local Markdown")
	serveCmd.Flags().Bool("no-post-size-limit", false, "disable the 10 MiB limit for local Markdown posts and uploads")
	serveCmd.Flags().String("theme", "", "use theme.css, or set --theme=path/to/theme.css relative to the blog root")
	serveCmd.Flags().Lookup("theme").NoOptDefVal = "theme.css"
	serveCmd.MarkFlagsMutuallyExclusive("theme", "store-only")

	rootCmd.AddCommand(serveCmd)
}
