package cmd

import (
	"a-leu/envman/model"
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:     "list",
	Short:   "Shows a list of all envs",
	Long:    "Shows a list of all environment variables in the file",
	Aliases: []string{"l"},
	Args:    cobra.ExactArgs(1),
	RunE:    runList,
}

func init() {
	rootCmd.AddCommand(listCmd)
}

func runList(cmd *cobra.Command, args []string) error {
	envSet, err := utils.ParseFile(args[0])
	if err != nil {
		cmd.SilenceUsage = true
		return err
	}

	printOrderedList(envSet)

	return nil
}

func printOrderedList(e *model.EnvSet) {
	vars := e.GetVars()
	for _, key := range e.GetKeys() {
		fmt.Printf("%s%c%s\n", key, '=', vars[key].GetValue())
	}
}
