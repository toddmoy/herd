package cmd

import (
	"fmt"
	"os"

	"github.com/mattn/go-isatty"
	"github.com/spf13/cobra"
	"github.com/toddmoy/herd/internal/git"
	"github.com/toddmoy/herd/internal/ui"
)

var (
	flagDirty  bool
	flagAhead  bool
	flagBehind bool
)

var statusCmd = &cobra.Command{
	Use:   "status",
	Short: "Show status of all repos",
	RunE:  runStatus,
}

func init() {
	// Register filter flags on both root (bare `herd`) and status subcommand
	for _, cmd := range []*cobra.Command{rootCmd, statusCmd} {
		cmd.Flags().BoolVar(&flagDirty, "dirty", false, "only show dirty repos")
		cmd.Flags().BoolVar(&flagAhead, "ahead", false, "only show repos ahead of upstream")
		cmd.Flags().BoolVar(&flagBehind, "behind", false, "only show repos behind upstream")
	}
	rootCmd.AddCommand(statusCmd)
}

func runStatus(cmd *cobra.Command, args []string) error {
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

	repos := git.InspectAll(paths, 8)
	repos = filterRepos(repos)

	if len(repos) == 0 {
		fmt.Fprintln(os.Stderr, "no repos match filters")
		return nil
	}

	isTTY := isatty.IsTerminal(os.Stdout.Fd()) || isatty.IsCygwinTerminal(os.Stdout.Fd())

	if isTTY && !flagNoColor {
		fmt.Print(ui.RenderTable(repos))
	} else {
		fmt.Print(ui.RenderPlain(repos))
	}

	for _, r := range repos {
		if r.Dirty || r.Error != nil {
			exitCode = 1
			return nil
		}
	}
	return nil
}

func filterRepos(repos []git.RepoInfo) []git.RepoInfo {
	if !flagDirty && !flagAhead && !flagBehind {
		return repos
	}
	var filtered []git.RepoInfo
	for _, r := range repos {
		if flagDirty && !r.Dirty {
			continue
		}
		if flagAhead && r.Ahead <= 0 {
			continue
		}
		if flagBehind && r.Behind <= 0 {
			continue
		}
		filtered = append(filtered, r)
	}
	return filtered
}

func discoverOpts() git.DiscoverOptions {
	opts := git.DiscoverOptions{
		File: flagFile,
		Dir:  flagDir,
	}
	// check if stdin has piped data
	fi, err := os.Stdin.Stat()
	if err == nil && (fi.Mode()&os.ModeCharDevice) == 0 {
		opts.Stdin = os.Stdin
	}
	return opts
}
