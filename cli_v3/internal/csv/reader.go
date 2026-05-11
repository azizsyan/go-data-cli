package csv

import (
	"encoding/csv"
	"io"
	"os"
)

func StreamCSV(
	filePath string,
	handler func([]string),
) (int, error) {

	file, err := os.Open(filePath)
	if err != nil {
		return 0, err
	}
	defer file.Close()

	reader := csv.NewReader(file)

	reader.LazyQuotes = true
	reader.FieldsPerRecord = -1
	reader.TrimLeadingSpace = true

	header, err := reader.Read()
	if err != nil {
		return 0, err
	}

	columnCount := len(header)

	for {

		record, err := reader.Read()

		if err == io.EOF {
			break
		}

		if err != nil {
			continue
		}

		if len(record) == 0 {
			continue
		}

		handler(record)
	}

	return columnCount, nil
}