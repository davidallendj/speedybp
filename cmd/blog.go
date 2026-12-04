package cmd

import (
	"git.towk2.me/towk/speedybp/internal/client"
	"github.com/spf13/cobra"
)

var blogCmd = &cobra.Command{
	Use:   "blog",
	Short: "Manage blogs and publish Markdown posts",
}

func blogClient(cmd *cobra.Command) client.SpeedyClient {
	host, _ := cmd.Flags().GetString("host")
	return client.New(host)
}

func init() {
	blogCmd.PersistentFlags().String("host", "http://localhost:5555", "SpeedyBP service URL")
	rootCmd.AddCommand(blogCmd)
}
