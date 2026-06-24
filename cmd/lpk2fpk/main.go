package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/ply20071108/lpk2fpk/internal/convert"
	"github.com/spf13/cobra"
)

func main() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "Error: %v\n", err)
		os.Exit(1)
	}
}

var rootCmd = &cobra.Command{
	Use:   "lpk2fpk [flags]",
	Short: "Convert LPK to FPK",
	Long:  "Convert LPK (Lazycat Package Kit) to FPK (fnOS Package Kit)",
	SilenceUsage:  true,
	SilenceErrors: true,
	RunE: func(cmd *cobra.Command, args []string) error {
		input, _ := cmd.Flags().GetString("input")
		if input == "" {
			cmd.Help()
			return nil
		}

		force, _ := cmd.Flags().GetBool("force")
		verbose, _ := cmd.Flags().GetBool("verbose")

		if _, err := os.Stat(input); os.IsNotExist(err) {
			return fmt.Errorf("input file %s not found", input)
		}

		output, _ := cmd.Flags().GetString("output")
		if output == "" {
			base := strings.TrimSuffix(input, filepath.Ext(input))
			base = strings.TrimSuffix(base, ".lpk")
			output = base + ".fpk"
		}

		if !force {
			if _, err := os.Stat(output); err == nil {
				return fmt.Errorf("output file %s already exists (use -f to overwrite)", output)
			}
		}

		conv := convert.New(input, output, verbose)
		if err := conv.Convert(); err != nil {
			return err
		}

		fmt.Printf("success: converted %s -> %s\n", filepath.Base(input), filepath.Base(output))
		return nil
	},
}

func init() {
	rootCmd.Flags().StringP("input", "i", "", "Input LPK file path")
	rootCmd.Flags().StringP("output", "o", "", "Output file path (default: input name with .fpk)")
	rootCmd.Flags().BoolP("force", "f", false, "Overwrite existing output file")
	rootCmd.Flags().BoolP("verbose", "v", false, "Verbose output")
}
