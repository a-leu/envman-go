package cmd

import (
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var getCmd = &cobra.Command{
	Use:     "get [KEY] [file]",
	Short:   "Shows a value of variable",
	Aliases: []string{"g"},
	Args:    cobra.ExactArgs(2),
	RunE:    runGet,
}

func init() {
	rootCmd.AddCommand(getCmd)
}

func runGet(cmd *cobra.Command, args []string) error {
	key, file := args[0], args[1]

	envSet, err := utils.ParseFile(file)
	if err != nil {
		cmd.SilenceUsage = true
		return err
	}

	envVar, exists := envSet.GetVars()[key]

	if !exists {
		cmd.SilenceUsage = true
		return fmt.Errorf("key %s not found in %s", utils.Red(key), file)
	}

	fmt.Println(envVar.GetValue())

	return nil
}
