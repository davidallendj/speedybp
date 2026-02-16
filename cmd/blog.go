package cmd

import (
	"os"

	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var blogArgs struct {
	ID          string
	Name        string
	Description string
	Files       []string
	Directories []string
}

var blogCmd = &cobra.Command{
	Use:   "blog",
	Short: `Commands related to managing blog collections.`,
	Long: `
Commands for managing blogs and content. See 'blog-*(1)' for more examples and 
in-depth documentation.

Typical workflow:

1. Create a new blog with service
2. Add/remove content to newly created blog
3. Fetch blog metadata and content from service
`,
	Run: func(cmd *cobra.Command, args []string) {
		if len(args) == 0 {
			err := cmd.Help()
			if err != nil {
				log.Error().
					Err(err).
					Msg("failed to show the command help for 'blog'")
			}
			os.Exit(0)
		}
	},
}

func init() {
	blogCmd.PersistentFlags().String("host", "http://localhost:5555", "Set the remote 'speedybp' service host.")
	rootCmd.AddCommand(blogCmd)
}
