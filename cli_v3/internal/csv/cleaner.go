package csv

import "strings"

type CleanOptions struct {
	RemoveDuplicates bool
	RemoveMissing    bool
	FillNA           bool
}

func CleanRow(
	record []string,
	options CleanOptions,
	duplicateMap map[string]bool,
) ([]string, bool) {

	isEmpty := true
	hasMissing := false

	for i, value := range record {

		trimmed := strings.TrimSpace(value)

		record[i] = trimmed

		if trimmed == "" {

			hasMissing = true

			if options.FillNA {
				record[i] = "N/A"
			}
		}

		if trimmed != "" {
			isEmpty = false
		}
	}

	if isEmpty {
		return nil, false
	}

	if options.RemoveMissing && hasMissing {
		return nil, false
	}

	if options.RemoveDuplicates {

		compareRow := record

		if len(record) > 1 {
			compareRow = record[1:]
		}

		key := strings.Join(compareRow, ",")

		if duplicateMap[key] {
			return nil, false
		}

		duplicateMap[key] = true
	}

	return record, true
}
