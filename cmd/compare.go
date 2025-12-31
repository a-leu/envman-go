package cmd

import (
	"a-leu/envman/model"
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

const (
	colorRed    = "\033[31m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorCyan   = "\033[36m"
	colorReset  = "\033[0m"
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
		fmt.Printf("%s%s Files are identical%s\n", colorGreen, "✓", colorReset)
		return
	}

	printDifferentValues(result.Different, filename1, filename2)
	printOnlyInFile(result.OnlyInFirst, filename1, colorYellow, "←")
	printOnlyInFile(result.OnlyInSecond, filename2, colorCyan, "→")

	fmt.Println()
}

func printDifferentValues(different []model.DiffEntry, filename1, filename2 string) {
	if len(different) == 0 {
		return
	}

	fmt.Printf("\n%s%s DIFFERENT VALUES%s\n", colorRed, "≠", colorReset)
	for _, entry := range different {
		fmt.Printf("  %s%s%s:\n", colorRed, entry.Key, colorReset)
		fmt.Printf("    %s← %s:%s %s\n", colorYellow, filename1, colorReset, entry.Value1)
		fmt.Printf("    %s→ %s:%s %s\n", colorCyan, filename2, colorReset, entry.Value2)
	}
}

func printOnlyInFile(vars []*model.EnvVar, filename, color, arrow string) {
	if len(vars) == 0 {
		return
	}

	fmt.Printf("\n%s%s ONLY IN %s%s\n", color, arrow, filename, colorReset)
	for _, v := range vars {
		fmt.Printf("  %s%s%s=%s\n", color, v.GetKey(), colorReset, v.GetValue())
	}
}
