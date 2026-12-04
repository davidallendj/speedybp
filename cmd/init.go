package cmd

import (
	"git.towk2.me/towk/speedybp/internal/server"
	"github.com/spf13/cobra"
)

var initCmd = &cobra.Command{
	Use:   "init root_path",
	Short: "Initialize the server data directory",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		service := server.New("")
		service.RootPath = args[0]
		return service.Init()
	},
}

func init() {
	rootCmd.AddCommand(initCmd)
}
