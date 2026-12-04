package cmd

import (
	"encoding/json"

	"github.com/spf13/cobra"
)

func init() {
	var id string
	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get blog metadata",
		Args:  cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			c := blogClient(cmd)
			b, err := c.GetBlog(cmd.Context(), id)
			if err != nil {
				return err
			}
			return json.NewEncoder(cmd.OutOrStdout()).Encode(b)
		},
	}
	cmd.Flags().StringVar(&id, "id", "", "Blog ID")
	cmd.MarkFlagRequired("id")
	blogCmd.AddCommand(cmd)
}
