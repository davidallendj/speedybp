package cmd

import (
	"io/fs"
	"os"
	"path/filepath"

	"git.towk2.me/towk/speedybp/internal/blog"
	"git.towk2.me/towk/speedybp/internal/client"
	"git.towk2.me/towk/speedybp/internal/markdown"
	"github.com/rs/zerolog/log"
	"github.com/spf13/cobra"
)

var blogUploadCmd = &cobra.Command{
	Use: "upload (host...)",
	Example: `
  // list existing blogs from running service
  speedybp blog list --host https://blog.example.com

  // upload content to an existing blog
  speedybp blog upload \
	--id my-blog \
	--name 'My Example Blog' \
	--file post-1.md \
	--file post-2.md \
	--directory other/posts \
	--host https://blog.example.com
`,
	Args:  cobra.NoArgs,
	Short: `Upload a blog collection with files to 'speedybp' server.`,
	Long: `
Upload a blog collection with files to 'speedybp' server to render and serve 
content for web pages.
`,
	Run: func(cmd *cobra.Command, args []string) {
		// read file contents and create posts
		var (
			host, _ = cmd.Flags().GetString("host")

			posts  []blog.Post
			header map[string]any
			err    error
		)

		var walkDir = func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				log.Error().
					Err(err).
					Str("path", path).
					Msg("failed to walk directory")
				return nil
			}

			// check if the current entry is a file and not a directory
			if !d.IsDir() {
				if filepath.Ext(path) == ".md" {
					blogArgs.Files = append(blogArgs.Files, path)
				}
			}

			return nil
		}

		// walk directories and add files to parse
		for _, path := range blogArgs.Directories {
			filepath.WalkDir(path, walkDir)
		}

		for _, path := range blogArgs.Files {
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
				os.Exit(1)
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

		// get existing blog by it's ID and add posts to it
		var (
			speedyClient = client.New(host)
			foundBlog    *blog.Blog
		)
		foundBlog, err = speedyClient.GetBlog(blogArgs.ID)
		if err != nil {
			log.Error().
				Err(err).
				Str("path", blogArgs.ID).
				Msg("failed to get blog with ID")
		}
		foundBlog.AddPosts(posts...)

		// upload files to all hosts from args
		err = speedyClient.UploadBlog(foundBlog)
		if err != nil {
			log.Error().
				Err(err).
				Msg("failed to upload blog")
		}
	},
}

func init() {
	blogUploadCmd.Flags().StringVar(&blogArgs.ID, "id", "", "Set the ID of the blog.")
	blogUploadCmd.Flags().StringVar(&blogArgs.Name, "name", "", "Set the name of the blog.")
	blogUploadCmd.Flags().StringSliceVarP(&blogArgs.Files, "files", "f", []string{}, "Set files to upload posts to blog. (optional)")
	blogUploadCmd.Flags().StringSliceVarP(&blogArgs.Directories, "directories", "d", []string{}, "Set the directories to traverse and upload markdown files. (optional)")

	blogUploadCmd.MarkFlagRequired("id")

	blogCmd.AddCommand(blogUploadCmd)
}
