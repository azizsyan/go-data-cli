package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

var cleanCmd = &cobra.Command{
	Use:   "clean [csv-file]",
	Short: "Clean CSV dataset",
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

		var cleanedRecords [][]string

		for _, row := range records {

			isEmpty := true

			for i, value := range row {

				trimmed := strings.TrimSpace(value)
				row[i] = trimmed

				if trimmed != "" {
					isEmpty = false
				}
			}

			if !isEmpty {
				cleanedRecords = append(cleanedRecords, row)
			}
		}

		outputFile := "cleaned_dataset.csv"

		outFile, err := os.Create(outputFile)
		if err != nil {
			fmt.Println("Error creating output file:", err)
			return
		}
		defer outFile.Close()

		writer := csv.NewWriter(outFile)

		err = writer.WriteAll(cleanedRecords)
		if err != nil {
			fmt.Println("Error writing cleaned CSV:", err)
			return
		}

		writer.Flush()

		fmt.Println("================================")
		fmt.Println("      GO DATA CLI - V2")
		fmt.Println("================================")
		fmt.Println()

		fmt.Println("Dataset cleaned successfully")
		fmt.Println("Output file:", outputFile)
	},
}

func init() {
	rootCmd.AddCommand(cleanCmd)
}
