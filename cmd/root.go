package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "juniordev",
	Short: "Junior Developer Debug Challenge API",
	Long: `A REST API with intentional bugs for junior developers to learn debugging.
This project uses Clean Architecture to give realistic production experience.`,
}

// Execute runs the root command
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags can be added here
}
