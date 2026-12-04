package cmd

import (
	"encoding/json"

	"github.com/spf13/cobra"
)

func init() {
	blogCmd.AddCommand(&cobra.Command{
		Use:   "list",
		Short: "List blogs",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := blogClient(cmd)
			blogs, err := c.ListBlogs(cmd.Context())
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(blogs)
		},
	})
}
