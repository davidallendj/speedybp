package cmd

import (
	"os"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var (
	blogId          string
	blogName        string
	blogDescription string
	blogFiles       []string
)

var blogCmd = &cobra.Command{
	Use:   "blog",
	Short: "Manage blog collections.",
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			err := cmd.Help()
			if err != nil {
				log.Error().Err(err).Msg("failed to show the command help for 'blog'")
			}
			os.Exit(0)
		}
	},
}

func init() {
	rootCmd.AddCommand(blogCmd)
}
