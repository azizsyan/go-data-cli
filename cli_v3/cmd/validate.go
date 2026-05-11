package cmd

import (
	"fmt"
	"time"

	csvutil "github.com/azizsyan/go-data-cli/internal/csv"
	fetchutil "github.com/azizsyan/go-data-cli/internal/fetch"
	utils "github.com/azizsyan/go-data-cli/pkg/utils"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [csv-file-or-url]",
	Short: "Validate CSV dataset",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {

		start := time.Now()

		filePath := args[0]

		// Detect remote URL
		if utils.IsURL(filePath) {

			fmt.Println()
			fmt.Println("Fetching remote dataset...")

			tempFile, err := fetchutil.DownloadFile(filePath)
			if err != nil {

				fmt.Println()
				fmt.Println("================================")
				fmt.Println("        GO DATA CLI - V3")
				fmt.Println("================================")
				fmt.Println()

				fmt.Println("Failed to fetch remote dataset")
				fmt.Printf("Reason: %v\n", err)

				return
			}

			fmt.Println("Remote dataset fetched successfully")

			filePath = tempFile
		}

		result := csvutil.ValidationResult{}

		duplicateMap := make(map[string]bool)

		columnCount, err := csvutil.StreamCSV(
			filePath,
			func(record []string) {

				csvutil.ValidateRow(
					record,
					duplicateMap,
					&result,
				)
			},
		)

		if err != nil {

			fmt.Println()
			fmt.Println("================================")
			fmt.Println("        GO DATA CLI - V3")
			fmt.Println("================================")
			fmt.Println()

			fmt.Println("Failed to validate dataset")
			fmt.Printf("Reason: %v\n", err)

			return
		}

		result.Columns = columnCount

		elapsed := time.Since(start)

		fmt.Println()
		fmt.Println("================================")
		fmt.Println("        GO DATA CLI - V3")
		fmt.Println("================================")
		fmt.Println()

		fmt.Println("Validation Report")
		fmt.Println("--------------------------------")
		fmt.Printf("Dataset: %s\n", filePath)
		fmt.Println()

		fmt.Printf("Rows: %d\n", result.Rows)
		fmt.Printf("Columns: %d\n", result.Columns)
		fmt.Printf(" Missing Values: %d\n", result.MissingValues)
		fmt.Printf("Duplicate Rows: %d\n", result.DuplicateRows)
		fmt.Printf("Empty Rows: %d\n", result.EmptyRows)
		fmt.Println()

		fmt.Printf("Processing Time: %s\n", elapsed)
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
