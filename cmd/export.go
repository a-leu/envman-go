package cmd

import (
	"a-leu/envman/model"
	"a-leu/envman/utils"
	"encoding/json"
	"fmt"
	"strings"

	"github.com/spf13/cobra"
)

var exportFormat string

var exportCmd = &cobra.Command{
	Use:     "export file [--format=json]",
	Short:   "export .env file",
	Long:    "Export .env file to one of these formats: json, shell, csv, md, yaml",
	Aliases: []string{"e"},
	Args:    cobra.ExactArgs(1),
	RunE:    runExport,
}

func init() {
	rootCmd.AddCommand(exportCmd)
	exportCmd.Flags().StringVarP(&exportFormat, "format", "f", "json", "Export format")
}

func runExport(cmd *cobra.Command, args []string) error {
	cmd.SilenceUsage = true

	envSet, err := utils.ParseFile(args[0])
	if err != nil {
		return err
	}

	if len(envSet.GetKeys()) == 0 {
		return fmt.Errorf("No variables found in the file %s", args[0])
	}

	switch exportFormat {
	case "json":
		printJson(envSet)
	case "shell":
		printShell(envSet)
	case "csv":
		printCsv(envSet)
	case "md":
		printMd(envSet)
	case "yaml":
		printYaml(envSet)
	}

	return nil
}

func printJson(envSet *model.EnvSet) {
	fmt.Println("{")
	keys := envSet.GetKeys()
	for i, key := range keys {
		value := envSet.Get(key).GetValue()
		valueJson, _ := json.Marshal(value)
		if i < len(keys)-1 {
			fmt.Printf("  %q: %s,\n", key, valueJson)
		} else {
			fmt.Printf("  %q: %s\n", key, valueJson)
		}
	}
	fmt.Println("}")
}

func printShell(envSet *model.EnvSet) {
	for _, key := range envSet.GetKeys() {
		value := envSet.Get(key).GetValue()
		escapedValue := strings.ReplaceAll(value, "'", "'\\''")
		fmt.Printf("export %s='%s'\n", key, escapedValue)
	}
}

func printCsv(envSet *model.EnvSet) {
	fmt.Println("key,value")
	for _, key := range envSet.GetKeys() {
		fmt.Printf("%s,%s\n", key, envSet.Get(key).GetValue())
	}
}

func printMd(envSet *model.EnvSet) {
	fmt.Println("| Key | Value |")
	fmt.Println("|-----|-------|")
	for _, key := range envSet.GetKeys() {
		fmt.Printf("| %s | %s |\n", key, envSet.Get(key).GetValue())
	}
}

func printYaml(envSet *model.EnvSet) {
	for _, key := range envSet.GetKeys() {
		fmt.Printf("%s: %q\n", key, envSet.Get(key).GetValue())
	}
}
