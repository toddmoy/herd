package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/toddmoy/herd/internal/git"
)

var lsCmd = &cobra.Command{
	Use:   "ls",
	Short: "List repo paths (one per line, for piping)",
	RunE:  runLs,
}

func init() {
	rootCmd.AddCommand(lsCmd)
}

func runLs(cmd *cobra.Command, args []string) error {
	opts := discoverOpts()
	paths, err := git.Discover(opts)
	if err != nil {
		return err
	}
	if len(paths) == 0 {
		fmt.Fprintln(os.Stderr, "no repos found")
		exitCode = 2
		return nil
	}

	for _, p := range paths {
		fmt.Println(p)
	}
	return nil
}
