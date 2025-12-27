package cmd

import (
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var list = &cobra.Command{
	Use:   "list",
	Short: "Shows a list of all envs",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {

		envSet, err := utils.ParseFile(args[0])
		if err != nil {
			fmt.Println(err)
			return
		}

		envSet.PrintOrderedList()
	},
}

func init() {
	rootCmd.AddCommand(list)
}
