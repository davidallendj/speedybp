package cmd

import (
	"encoding/json"
	"fmt"

	"git.towk2.me/towk/speedybp/internal/blog"
	"git.towk2.me/towk/speedybp/internal/client"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var blogGetCmd = &cobra.Command{
	Use: "get [blog_id] (--host)",
	Example: `
  // get information about a set of blogs
  speedybp blog get b-20260101 intro --host https://blog.example.com
`,
	Args:  cobra.NoArgs,
	Short: `Get a blog collection metadata.`,
	Long: `
Get a blog collection metadata without the posts. This command requires that you
set the '--host' flag for the remote 'speedybp' service. To get individual posts, 
see 'blog-post-get(1)'.
`,
	Run: func(cmd *cobra.Command, args []string) {
		var (
			host, _ = cmd.PersistentFlags().GetString("host")

			speedyClient = client.New(host)
			foundBlog    *blog.Blog
			content      []byte
			err          error
		)

		foundBlog, err = speedyClient.GetBlog(blogArgs.ID)
		if err != nil {
			log.Error().
				Err(err).
				Str("path", blogArgs.ID).
				Msg("failed to get blog with ID")
		}

		content, err = json.Marshal(foundBlog)
		if err != nil {
			log.Error().
				Err(err).
				Str("host", host).
				Msg("failed to marshal blog contents")
		}
		fmt.Println(content)
	},
}

func init() {
	blogGetCmd.Flags().StringVar(&blogArgs.ID, "id", "", "Set the ID for the blog.")

	blogGetCmd.MarkFlagRequired("id")

	blogCmd.AddCommand(blogGetCmd)
}
