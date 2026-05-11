package cmd

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var validateCmd = &cobra.Command{
	Use:   "validate [csv-file]",
	Short: "Validate CSV dataset",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {

		filePath := args[0]

		file, err := os.Open(filePath)
		if err != nil {
			fmt.Println("Error opening file:", err)
			return
		}
		defer file.Close()

		reader := csv.NewReader(file)

		records, err := reader.ReadAll()
		if err != nil {
			fmt.Println("Error reading CSV:", err)
			return
		}

		if len(records) == 0 {
			fmt.Println("CSV file is empty")
			return
		}

		missingValues := 0
		emptyRows := 0

		duplicateMap := make(map[string]bool)
		duplicateRows := 0

		for _, row := range records {

			isEmpty := true

			rowString := ""

			for _, value := range row {

				rowString += value

				if value == "" {
					missingValues++
				}

				if value != "" {
					isEmpty = false
				}
			}

			if isEmpty {
				emptyRows++
			}

			if duplicateMap[rowString] {
				duplicateRows++
			} else {
				duplicateMap[rowString] = true
			}
		}

		fmt.Println("================================")
		fmt.Println("      GO DATA CLI - V2")
		fmt.Println("================================")
		fmt.Println()

		fmt.Println("Validation Report")
		fmt.Println("-----------------")
		fmt.Println("Dataset:", filePath)
		fmt.Println()

		fmt.Println("Missing Values:", missingValues)
		fmt.Println("Duplicate Rows:", duplicateRows)
		fmt.Println("Empty Rows:", emptyRows)
	},
}

func init() {
	rootCmd.AddCommand(validateCmd)
}
