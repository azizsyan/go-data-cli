package cmd

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"
	"time"

	csvutil "github.com/azizsyan/go-data-cli/internal/csv"
	"github.com/spf13/cobra"
)

var (
	removeDuplicates bool
	removeMissing    bool
	fillNA           bool
)

var cleanCmd = &cobra.Command{
	Use:   "clean [csv-file]",
	Short: "Clean CSV dataset",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {

		filePath := args[0]

		inputFile, err := os.Open(filePath)
		if err != nil {
			fmt.Println("Error:", err)
			return
		}
		defer inputFile.Close()

		reader := csv.NewReader(inputFile)

		headers, err := reader.Read()
		if err != nil {
			fmt.Println("Error reading headers:", err)
			return
		}

		operations := []string{}

		if fillNA {
			operations = append(operations, "fill-na")
		}

		if removeDuplicates {
			operations = append(operations, "remove-duplicates")
		}

		if removeMissing {
			operations = append(operations, "remove-missing")
		}

		version := time.Now().Unix()

		operationName := "default"

		if len(operations) > 0 {
			operationName = strings.Join(operations, "_")
		}

		outputFile := fmt.Sprintf(
			"processed/cleaned_v%d_%s.csv",
			version,
			operationName,
		)

		outFile, err := os.Create(outputFile)
		if err != nil {
			fmt.Println("Error creating output file:", err)
			return
		}
		defer outFile.Close()

		writer := csv.NewWriter(outFile)

		writer.Write(headers)

		options := csvutil.CleanOptions{
			RemoveDuplicates: removeDuplicates,
			RemoveMissing:    removeMissing,
			FillNA:           fillNA,
		}

		duplicateMap := make(map[string]bool)

		for {

			record, err := reader.Read()

			if err != nil {
				break
			}

			cleanedRow, keep := csvutil.CleanRow(
				record,
				options,
				duplicateMap,
			)

			if keep {
				writer.Write(cleanedRow)
			}
		}

		writer.Flush()
		csvutil.WriteHistoryLog(
			operations,
			filePath,
			outputFile,
		)

		fmt.Println("================================")
		fmt.Println("      GO DATA CLI - V3")
		fmt.Println("================================")
		fmt.Println()

		fmt.Println("Dataset cleaned successfully")
		fmt.Println("Output:", outputFile)
	},
}

func init() {

	cleanCmd.Flags().BoolVar(
		&removeDuplicates,
		"remove-duplicates",
		false,
		"Remove duplicate rows",
	)

	cleanCmd.Flags().BoolVar(
		&removeMissing,
		"remove-missing",
		false,
		"Remove rows with missing values",
	)

	cleanCmd.Flags().BoolVar(
		&fillNA,
		"fill-na",
		false,
		"Fill missing values with N/A",
	)

	rootCmd.AddCommand(cleanCmd)
}
