package cmd

import (
	"git.towk2.me/towk/speedybp/internal/server"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init",
	Short: "Initialize server defaults at path",
	Example: `
  // initialize server at path
  speedybp serve init path/to/server/root
`,
	Run: func(cmd *cobra.Command, args []string) {
		var (
			host, _ = cmd.Flags().GetString("host")
			service = server.New(host)
		)

		service.RootPath = args[0]
		service.Init()
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
