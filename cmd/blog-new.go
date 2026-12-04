package cmd

import (
	"fmt"

	"git.towk2.me/towk/speedybp/internal/blog"
	"github.com/spf13/cobra"
)

func init() {
	var id, name, description string
	cmd := &cobra.Command{
		Use:     "new [root_path]",
		Short:   "Create a blog on the server (or initialize one at a local path)",
		Example: `speedybp blog new --id my-blog --name "My Blog"`,
		Args:    cobra.MaximumNArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			label := name
			if label == "" {
				label = id
			}
			if len(args) == 1 {
				b := blog.NewBlog(id, args[0])
				b.Name, b.Description = label, description
				return b.Init()
			}
			c := blogClient(cmd)
			b, err := c.CreateBlog(cmd.Context(), id, label, description)
			if err != nil {
				return err
			}
			_, err = fmt.Fprintln(cmd.OutOrStdout(), b.ID)
			return err
		},
	}
	cmd.Flags().StringVar(&id, "id", "", "Blog ID")
	cmd.Flags().StringVar(&name, "name", "", "Blog name (defaults to ID)")
	cmd.Flags().StringVar(&description, "description", "", "Blog description")
	cmd.MarkFlagRequired("id")
	blogCmd.AddCommand(cmd)
}
