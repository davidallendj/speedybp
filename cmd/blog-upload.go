package cmd

import (
	"os"

	"git.towk2.me/towk/speedybp/internal/blog"
	"git.towk2.me/towk/speedybp/internal/client"
	"git.towk2.me/towk/speedybp/internal/markdown"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var blogUploadCmd = &cobra.Command{
	Use: "upload [hosts...]",
	Example: `  // upload blog post with arguments
  speedybp blog upload --id my-blog --name 'My Example Blog' -f post-1.md -f post-2.md https://blog.example.com`,
	Args:  cobra.MinimumNArgs(1),
	Short: `Upload a blog collection with files to 'speedybp' server.`,
	Long:  `Upload a blog collection with files to 'speedybp' server to render and serve content for web pages.`,
	Run: func(cmd *cobra.Command, args []string) {
		// read file contents and create posts
		var (
			posts        []blog.Post
			header       map[string]any
			speedyClient client.SpeedyClient
			err          error
		)
		for _, path := range blogFiles {
			contents, err := os.ReadFile(path)
			if err != nil {
				log.Error().
					Err(err).
					Str("path", path).
					Msg("failed to read file contents")
				os.Exit(1)
			}

			// extract frontmatter to set post fields
			header, contents, err = markdown.ParseHeader(contents)
			if err != nil {
				log.Error().
					Err(err).
					Str("path", path).
					Msg("failed to parse header from markdown")
			}

			// assert that there is an "id" key in the header
			if _, ok := header["id"]; !ok {
				log.Error().
					Err(err).
					Str("path", path).
					Msg("requires 'id' key in metadata")
				os.Exit(1)
			}

			// create a new post and add to collection
			post := blog.NewPost(header["id"].(string), header)
			post.Contents = contents
			posts = append(posts, post)
		}

		// create new blog and add posts to it
		newBlog := blog.NewBlog(blogId, "")
		newBlog.AddPosts(posts...)

		// upload files to all hosts from args
		speedyClient = client.New()
		err = speedyClient.UploadBlog(&newBlog)
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to upload blog")
		}

	},
}

func init() {
	blogUploadCmd.Flags().StringVar(&blogId, "id", "", "Set the ID of the blog.")
	blogUploadCmd.Flags().StringVar(&blogName, "name", "", "Set the name of the blog.")
	// blogUploadCmd.Flags().StringSliceVarP(&files, "files", "f", []string{}, "Set files to upload posts to blog. (optional)")

	blogUploadCmd.MarkFlagRequired("id")
	blogUploadCmd.MarkFlagRequired("name")

	blogCmd.AddCommand(blogUploadCmd)
}
