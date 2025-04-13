package cmd

var blogUploadCmd = &cobra.Command{
	Use:     "upload [hosts...]",
	Example: "speedybp blog upload --id my-blog --name 'My Example Blog' -f post-1.md -f post-2.md https://blog.example.com",
	Short:   "Upload a blog collection with files to 'speedyby' server.",
	Long:    "Upload a blog collection with files to 'speedyby' server to render and serve content for web pages.",
	Run: func(cmd *cobra.Command, args []string) {
		// read contents from args
		for _, path := range blogFiles {
			contents, err := os.ReadFile(path)
			if err != nil {
				log.Error().Err(err).Msg("failed to read file contents")
				os.Exit(1)
			}
		}

		// upload files to all hosts from args
		newBlog := blog.NewBlog(blogId, rootPath string)
	},
}

func init() {
	blogCmd.AddCommand(blogUploadCmd)
}
