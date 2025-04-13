package cmd

import (
	"github.com/davidallendj/speedybp/internal/blog"
	"github.com/spf13/cobra"
)

var blogNewCmd = &cobra.Command{
	Use:     "new [path]",
	Example: "new --id my-blog --name 'My Example Blog' -f post-1.md -f post-2.md ./path/to/save/blog",
	Short:   "Create a new blog managable by 'speedybp'.",
	Args:    cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		var (
			rootPath = args[0]
		)

		newBlog := blog.NewBlog(blogId, rootPath)
		newBlog.Init()

		// create a new blog at specified path

	},
}

func init() {
	blogNewCmd.Flags().StringVar(&blogId, "id", "", "Set the ID of the blog collection (required)")
	blogNewCmd.Flags().StringVar(&blogName, "name", "", "Set the name of the blog collection")
	blogNewCmd.Flags().StringVar(&blogDescription, "description", "", "Set the description for the blog collection")
	blogNewCmd.Flags().StringSliceVarP(&blogFiles, "file", "f", []string{}, "Files to read into STDIN")

	blogCmd.AddCommand(blogNewCmd)
}
