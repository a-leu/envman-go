package cmd

import (
	"a-leu/envman/model"
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var compareCmd = &cobra.Command{
	Use:     "compare <file1> <file2>",
	Short:   "Compare two .env files",
	Long:    "Compare two .env files and show differences, including keys with different values and keys unique to each file.",
	Aliases: []string{"c"},
	Args:    cobra.ExactArgs(2),
	RunE:    runCompare,
}

func init() {
	rootCmd.AddCommand(compareCmd)
}

func runCompare(cmd *cobra.Command, args []string) error {
	filename1, filename2 := args[0], args[1]

	envSet1, err := utils.ParseFile(filename1)
	if err != nil {
		cmd.SilenceUsage = true
		return err
	}

	envSet2, err := utils.ParseFile(filename2)
	if err != nil {
		cmd.SilenceUsage = true
		return err
	}

	result := envSet1.Compare(envSet2)
	printComparisonResult(result, filename1, filename2)

	return nil
}

func printComparisonResult(result *model.ComparisonResult, filename1, filename2 string) {
	if result.IsIdentical() {
		fmt.Printf("%s\n", utils.Green("✓ Files are identical"))
		return
	}

	printDifferentValues(result.Different, filename1, filename2)
	printOnlyInFile(result.OnlyInFirst, filename1, utils.ColorYellow, "←")
	printOnlyInFile(result.OnlyInSecond, filename2, utils.ColorCyan, "→")

	fmt.Println()
}

func printDifferentValues(different []model.DiffEntry, filename1, filename2 string) {
	if len(different) == 0 {
		return
	}

	fmt.Printf("\n%s\n", utils.Red("≠ DIFFERENT VALUES"))
	for _, entry := range different {
		fmt.Printf("  %s:\n", utils.Red(entry.Key))
		fmt.Printf("    %s← %s:%s %s\n", utils.ColorYellow, filename1, utils.ColorReset, entry.Value1)
		fmt.Printf("    %s→ %s:%s %s\n", utils.ColorCyan, filename2, utils.ColorReset, entry.Value2)
	}
}

func printOnlyInFile(vars []*model.EnvVar, filename, color, arrow string) {
	if len(vars) == 0 {
		return
	}

	fmt.Printf("\n%s%s ONLY IN %s%s\n", color, arrow, filename, utils.ColorReset)
	for _, v := range vars {
		fmt.Printf("  %s%s%s=%s\n", color, v.GetKey(), utils.ColorReset, v.GetValue())
	}
}
