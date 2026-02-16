package cmd

import (
	"git.towk2.me/towk/speedybp/internal/blog"
	"git.towk2.me/towk/speedybp/internal/client"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var blogListCmd = &cobra.Command{
	Use: "list [blog_id]",
	Example: `
  // list existing blogs from running service from localhost
  speedybp blog list

  // list existing blogs from specified host
  speedybp blog list --host https://blog.example.com
`,
	Args:  cobra.MaximumNArgs(1),
	Short: ``,
	Long: `
`,
	Run: func(cmd *cobra.Command, args []string) {
		var (
			host, _ = cmd.Flags().GetString("host")

			speedybpClient = client.New(host)
			// contents       []byte
			blogs []*blog.Blog
			err   error
		)

		blogs, err = speedybpClient.ListBlogs()
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to get blogs from server")
			return
		}

		// contents, err = json.Marshal(blogs)
		// if err != nil {
		// 	log.Error().
		// 		Err(err).
		// 		Msg("failed to marshal blogs")
		// 	return
		// }

		log.Info().Any("blogs", blogs).Send()
	},
}

func init() {
	blogListCmd.Flags().StringVar(&blogArgs.ID, "id", "", "Set the ID for the blog.")

	blogCmd.AddCommand(blogListCmd)
}
