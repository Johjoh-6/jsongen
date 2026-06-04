package main

import (
	"fmt"
	"jsongen/internal/lang"
	"jsongen/internal/utils"
	"jsongen/pkg/config"
	"log"
	"os"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

var (
	inputFlag  string
	langFlag   string
	outputFlag string
	prettyFlag bool
)

var rootCmd = &cobra.Command{
	Use:   "jsongen",
	Short: "Generate type-safe code from JSON",
	Long: `jsongen is a CLI tool that converts JSON data into strongly-typed
code structures (Go structs, TypeScript types, Python dataclasses, etc.),
speeding up development by automating boilerplate model generation.`,
}

var generateCmd = &cobra.Command{
	Use:     "generate",
	Short:   "Generate code from JSON",
	Aliases: []string{"gen", "g"},
	Run: func(cmd *cobra.Command, args []string) {
		cfg := &config.Config{
			Input:  inputFlag,
			Lang:   langFlag,
			Output: outputFlag,
			Pretty: prettyFlag,
		}

		if err := cfg.Validate(); err != nil {
			log.Fatalf("Configuration error: %v\n", err)
		}

		// Get the appropriate generator
		generator, err := lang.GetGenerator(cfg.Lang)
		if err != nil {
			log.Fatalf("Failed to get generator: %v\n", err)
		}

		// Read input (file or clipboard)
		jsonData, err := utils.ReadInput(cfg.Input)
		if err != nil {
			log.Fatalf("Failed to read input: %v\n", err)
		}

		// Generate code
		code, err := generator.Generate(jsonData, cfg.Pretty)
		if err != nil {
			log.Fatalf("Generation failed: %v\n", err)
		}

		// Write output
		if err := utils.WriteOutput(cfg.Output, code); err != nil {
			log.Fatalf("Failed to write output: %v\n", err)
		}
	},
}

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List supported languages",
	Long:  "Display all supported target languages for code generation.",
	Run: func(cmd *cobra.Command, args []string) {
		languages := getLanguageList()
		fmt.Println("Supported languages:")
		for _, lang := range languages {
			fmt.Printf("  - %s (%s)\n", config.SupportedLanguages[lang], lang)
		}
	},
}

var setDefaultCmd = &cobra.Command{
	Use:   "set-default [language]",
	Short: "Set default language for future runs",
	Long:  "Set the default target language to use when -lang flag is omitted.",
	Args:  cobra.ExactArgs(1),
	Run: func(cmd *cobra.Command, args []string) {
		lang := args[0]
		normalized, ok := config.NormalizeLanguage(lang)
		if !ok {
			log.Fatalf("Unsupported language: %s. Supported: %s\n",
				lang, strings.Join(getLanguageList(), ", "))
		}

		// Save to config file or environment
		if err := config.SaveDefaultLanguage(normalized); err != nil {
			log.Fatalf("Failed to set default: %v\n", err)
		}
		fmt.Printf("Default language set to: %s\n", normalized)
	},
}

// var helpCmd = &cobra.Command{
// 	Use:   "help",
// 	Short: "Show help for a command",
// 	Long:  "Show help for a command.",
// 	Run: func(cmd *cobra.Command, args []string) {
// 		if len(args) == 0 {
// 			rootCmd.Help()
// 			return
// 		}

// 		cmd, _, err := rootCmd.Find(args)
// 		if err != nil {
// 			fmt.Printf("Unknown command: %s\n", args)
// 			return
// 		}
// 		cmd.Help()
// 	},
// }

func getLanguageList() []string {
	keys := make([]string, 0, len(config.SupportedLanguages))
	for k := range config.SupportedLanguages {
		keys = append(keys, k)
	}
	// sort the keys alphabetically
	sort.Strings(keys)
	return keys
}

func init() {
	rootCmd.AddCommand(generateCmd, listCmd, setDefaultCmd)

	generateCmd.Flags().StringVarP(&inputFlag, "input", "i", "", "Path to JSON file (omit to use clipboard)")
	generateCmd.Flags().StringVarP(&langFlag, "lang", "l", "", "Target language (default: go)")
	generateCmd.Flags().StringVarP(&outputFlag, "output", "o", "", "Output file path (omit to print to stdout)")
	generateCmd.Flags().BoolVarP(&prettyFlag, "pretty", "p", false, "Pretty-print the output code")

	// Set default language if not provided
	generateCmd.PreRun = func(cmd *cobra.Command, args []string) {
		if langFlag == "" {
			if defaultLang, err := config.LoadDefaultLanguage(); err == nil {
				langFlag = defaultLang
			} else {
				langFlag = "go" // Fallback
			}
		}
	}
}

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}
