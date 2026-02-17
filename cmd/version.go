package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print the version number",
	Long:  `All software has versions. This is Junior Dev Challenge's`,
	Run: func(cmd *cobra.Command, args []string) {
		fmt.Println("Junior Dev Challenge v1.0.0")
		fmt.Println("A debugging learning project with Clean Architecture")
	},
}

func init() {
	rootCmd.AddCommand(versionCmd)
}
