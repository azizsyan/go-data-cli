package cmd

import (
	"encoding/csv"
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats [csv-file]",
	Short: "Analyze CSV dataset statistics",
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

		rowCount := len(records) - 1
		columnCount := len(records[0])

		missingValues := 0

		for _, row := range records {
			for _, value := range row {
				if value == "" {
					missingValues++
				}
			}
		}

		fmt.Println("================================")
		fmt.Println("      GO DATA CLI - V1")
		fmt.Println("================================")
		fmt.Println()

		fmt.Println("Dataset:", filePath)
		fmt.Println()

		fmt.Println("Rows:", rowCount)
		fmt.Println("Columns:", columnCount)
		fmt.Println("Missing Values:", missingValues)
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}
