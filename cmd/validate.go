package cmd

import (
	"a-leu/envman/model"
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var requiredVars []string

var validateCmd = &cobra.Command{
	Use:     "validate file [--required=FOO,BAR,BAZ]",
	Short:   "Validate .env file",
	Aliases: []string{"v"},
	Args:    cobra.ExactArgs(1),
	RunE:    runValidate,
}

func init() {
	rootCmd.AddCommand(validateCmd)
	validateCmd.Flags().StringSliceVar(&requiredVars, "required", []string{}, "Required variables (comma-separated)")
}

func runValidate(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	envSet, err := utils.ParseFile(args[0])
	if err != nil {
		return err
	}

	if len(requiredVars) == 0 {
		printAllKeys(envSet, args[0])
		return nil
	}

	return validateRequired(envSet, requiredVars)
}

func printAllKeys(envSet *model.EnvSet, filename string) {
	fmt.Printf("File: %s\n", filename)
	fmt.Printf("Variables found: %d\n\n", len(envSet.GetKeys()))

	for _, key := range envSet.GetKeys() {
		fmt.Println("  -", key)
	}

	fmt.Println("\n💡 Tip: Use --required flag to validate specific variables")
}

func validateRequired(envSet *model.EnvSet, requiredVars []string) error {
	var missingVars []string

	for _, v := range requiredVars {
		if envVar, exists := envSet.GetVars()[v]; !exists || envVar.GetValue() == "" {
			missingVars = append(missingVars, v)
		}
	}

	if len(missingVars) > 0 {
		fmt.Println(utils.Red("Validation FAILED"))
		fmt.Println("MISSING required variables:")
		for _, key := range missingVars {
			fmt.Printf("  - %s\n", key)
		}
		return fmt.Errorf("validation failed")
	}

	fmt.Println(utils.Green("Validation PASSED"))
	fmt.Printf("All %d required variables are present\n", len(requiredVars))
	return nil
}
