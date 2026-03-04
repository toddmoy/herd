package cmd

import (
	"fmt"
	"os"
	"sync"

	"github.com/spf13/cobra"
	"github.com/toddmoy/herd/internal/git"
)

var flagDryRun bool

var pullCmd = &cobra.Command{
	Use:   "pull",
	Short: "Pull all repos",
	RunE:  runPull,
}

func init() {
	pullCmd.Flags().BoolVar(&flagDryRun, "dry-run", false, "show what would be pulled")
	rootCmd.AddCommand(pullCmd)
}

type pullResult struct {
	name   string
	output string
	err    error
}

func runPull(cmd *cobra.Command, args []string) error {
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

	if flagDryRun {
		for _, p := range paths {
			info := git.Inspect(p)
			fmt.Printf("  %s\t%s\t%s\n", info.Name, info.Branch, info.SyncStatus())
		}
		return nil
	}

	results := make(chan pullResult, len(paths))
	var wg sync.WaitGroup
	sem := make(chan struct{}, 4)

	for _, p := range paths {
		wg.Add(1)
		go func(path string) {
			defer wg.Done()
			sem <- struct{}{}
			defer func() { <-sem }()

			name := git.Inspect(path).Name
			out, err := git.RunGit(path, "pull")
			results <- pullResult{name: name, output: out, err: err}
		}(p)
	}

	go func() {
		wg.Wait()
		close(results)
	}()

	for r := range results {
		if r.err != nil {
			exitCode = 1
			fmt.Fprintf(os.Stderr, "✗ %-14s %s\n", r.name, r.output)
		} else {
			fmt.Printf("✓ %-14s %s\n", r.name, summarizePull(r.output))
		}
	}

	return nil
}

func summarizePull(output string) string {
	if output == "Already up to date." || output == "Already up to date" {
		return "Already up to date"
	}
	return output
}
