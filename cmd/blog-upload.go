package cmd

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	var id string
	var files, directories []string
	cmd := &cobra.Command{
		Use:     "upload",
		Short:   "Publish Markdown files to an existing blog",
		Example: "speedybp blog upload --id my-blog --files hello.md",
		Args:    cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			paths := append([]string(nil), files...)
			for _, directory := range directories {
				err := filepath.WalkDir(directory, func(path string, entry fs.DirEntry, err error) error {
					if err != nil {
						return err
					}
					if entry.Type().IsRegular() && strings.EqualFold(filepath.Ext(path), ".md") {
						paths = append(paths, path)
					}
					return nil
				})
				if err != nil {
					return err
				}
			}
			if len(paths) == 0 {
				return fmt.Errorf("no Markdown files found; use --files or --directories")
			}
			c := blogClient(cmd)
			for _, path := range paths {
				file, err := os.Open(path)
				if err != nil {
					return err
				}
				location, err := c.UploadPost(cmd.Context(), id, file)
				file.Close()
				if err != nil {
					return fmt.Errorf("publish %s: %w", path, err)
				}
				if _, err := fmt.Fprintln(cmd.OutOrStdout(), location); err != nil {
					return err
				}
			}
			return nil
		},
	}
	cmd.Flags().StringVar(&id, "id", "", "Blog ID")
	cmd.Flags().StringSliceVarP(&files, "files", "f", nil, "Markdown files to publish")
	cmd.Flags().StringSliceVarP(&directories, "directories", "d", nil, "Directories to search recursively for Markdown files")
	cmd.MarkFlagRequired("id")
	blogCmd.AddCommand(cmd)
}
