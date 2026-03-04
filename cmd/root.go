package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	flagDir     string
	flagFile    string
	flagNoColor bool
	exitCode    int
)

var rootCmd = &cobra.Command{
	Use:           "herd",
	Short:         "Multi-repo status and sync",
	Long:          "One command, all your repos.",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE:          runStatus,
}

func init() {
	rootCmd.PersistentFlags().StringVarP(&flagDir, "dir", "d", "", "target directory (default: CWD)")
	rootCmd.PersistentFlags().StringVarP(&flagFile, "file", "f", "", "explicit herdfile path")
	rootCmd.PersistentFlags().BoolVar(&flagNoColor, "no-color", false, "disable styled output")
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		if exitCode == 0 {
			exitCode = 1
		}
	}
	os.Exit(exitCode)
}
