package cmd

import (
	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:     "validate <file1> --required=ENV_1,ENV_2",
	Short:   "Validate .env file",
	Long:    "Validate .env file for syntax. As optional you can check required variables",
	Aliases: []string{"v"},
	Args:    cobra.ExactArgs(2),
	Run:     runCompare,
}

func init() {
	rootCmd.AddCommand(validateCmd)
}

func runValidate(cmd *cobra.Command, args []string) {

}
