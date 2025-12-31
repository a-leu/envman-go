package cmd

import (
	"a-leu/envman/model"
	"a-leu/envman/utils"
	"fmt"

	"github.com/spf13/cobra"
)

var compare = &cobra.Command{
	Use:   "compare",
	Short: "Comparison of two .env files",
	Args:  cobra.ExactArgs(2),
	Run: func(cmd *cobra.Command, args []string) {

		filename1, filename2 := args[0], args[1]

		envSet1, err := utils.ParseFile(filename1)
		if err != nil {
			fmt.Println(err)
			return
		}

		envSet2, err := utils.ParseFile(filename2)
		if err != nil {
			fmt.Println(err)
			return
		}

		printComparisonResult(envSet1, envSet2, filename1, filename2)
	},
}

func init() {
	rootCmd.AddCommand(compare)
}

func printComparisonResult(set1, set2 *model.EnvSet, filename1, filename2 string) {
	vars1 := set1.GetVars()
	vars2 := set2.GetVars()

	var different []string
	var onlyInFirst []string
	var onlyInSecond []string

	// Check in first set
	for _, key := range set1.GetKeys() {
		if v2, exists := vars2[key]; exists {
			if vars1[key].GetValue() != v2.GetValue() {
				different = append(different, key)
			}
		} else {
			onlyInFirst = append(onlyInFirst, key)
		}
	}

	// Check in second set
	for _, key := range set2.GetKeys() {
		if _, exists := vars1[key]; !exists {
			onlyInSecond = append(onlyInSecond, key)
		}
	}

	// Print results
	if len(different) > 0 {
		fmt.Printf("\nDIFFERENT VALUES")
		for _, key := range different {
			fmt.Printf("\n  %s:\n", key)
			fmt.Printf("    %s: %s\n", filename1, vars1[key].GetValue())
			fmt.Printf("    %s: %s\n", filename2, vars2[key].GetValue())
		}
	}

	if len(onlyInFirst) > 0 {
		fmt.Printf("\nONLY IN %s\n", filename1)
		for _, key := range onlyInFirst {
			fmt.Printf("  %s=%s\n", key, vars1[key].GetValue())
		}
	}

	if len(onlyInSecond) > 0 {
		fmt.Printf("\nONLY IN %s\n", filename2)
		for _, key := range onlyInSecond {
			fmt.Printf("  %s=%s\n", key, vars2[key].GetValue())
		}
	}

	if len(different) == 0 && len(onlyInFirst) == 0 && len(onlyInSecond) == 0 {
		fmt.Println("Env files are identical")
	}
}
