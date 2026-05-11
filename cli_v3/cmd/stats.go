package cmd

import (
	"fmt"

	csvutil "github.com/azizsyan/go-data-cli/internal/csv"
	fetchutil "github.com/azizsyan/go-data-cli/internal/fetch"
	utils "github.com/azizsyan/go-data-cli/pkg/utils"

	"github.com/spf13/cobra"
)

var statsCmd = &cobra.Command{
	Use:   "stats [csv-file-or-url]",
	Short: "Analyze CSV dataset statistics",
	Args:  cobra.ExactArgs(1),

	Run: func(cmd *cobra.Command, args []string) {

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

		rows := 0
		missingValues := 0

		columnCount, err := csvutil.StreamCSV(
			filePath,
			func(record []string) {

				rows++

				for _, value := range record {

					if value == "" {
						missingValues++
					}
				}
			},
		)

		if err != nil {

			fmt.Println()
			fmt.Println("================================")
			fmt.Println("        GO DATA CLI - V3")
			fmt.Println("================================")
			fmt.Println()

			fmt.Println("Failed to process dataset")
			fmt.Printf("Reason: %v\n", err)

			return
		}

		fmt.Println()
		fmt.Println("================================")
		fmt.Println("        GO DATA CLI - V3")
		fmt.Println("================================")
		fmt.Println()

		fmt.Println("Dataset:", filePath)
		fmt.Println()

		fmt.Printf("Rows: %d\n", rows)
		fmt.Printf("Columns: %d\n", columnCount)
		fmt.Printf("Missing Values: %d\n", missingValues)
		fmt.Println()
	},
}

func init() {
	rootCmd.AddCommand(statsCmd)
}