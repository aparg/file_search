package searchcmd

import (
	"fmt"

	"github.com/aparg/file-search/cmd"
	"github.com/aparg/file-search/internal/search"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search",
	Short: "Search for a pattern in files",
	RunE: func(cmd *cobra.Command, args []string) error {
		if len(args) < 1 {
			return fmt.Errorf("pattern is required")
		}

		cfg := search.Config{
			Pattern:    args[0],
			Dir:        dir,
			Ext:        ext,
			IgnoreCase: ignoreCase,
			Workers:    workers,
		}

		matches, err := search.Run(cfg)
		if err != nil {
			return err
		}

		for _, m := range matches {
			fmt.Printf("%s:%d: %s\n", m.File, m.Line, m.Content)
		}

		return nil
	},
}

var dir, ext string
var ignoreCase bool
var workers int

func init() {
	searchCmd.Flags().StringVarP(&dir, "dir", "d", ".", "directory to search")
	searchCmd.Flags().StringVarP(&ext, "ext", "e", "", "file extension filter e.g. .go")
	searchCmd.Flags().BoolVarP(&ignoreCase, "ignore-case", "i", false, "case insensitive search")
	searchCmd.Flags().IntVarP(&workers, "workers", "w", 4, "number of parallel workers")
	cmd.RootCmd.AddCommand(searchCmd)
}
