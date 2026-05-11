package csv

type ValidationResult struct {
	Rows           int
	Columns        int
	MissingValues  int
	DuplicateRows  int
	EmptyRows      int
}

func ValidateRow(
	record []string,
	duplicateMap map[string]bool,
	result *ValidationResult,
) {

	result.Rows++

	if result.Columns == 0 {
		result.Columns = len(record)
	}

	isEmpty := true

	rowString := ""

	for _, value := range record {

		rowString += value

		if value == "" {
			result.MissingValues++
		}

		if value != "" {
			isEmpty = false
		}
	}

	if isEmpty {
		result.EmptyRows++
	}

	if duplicateMap[rowString] {
		result.DuplicateRows++
	} else {
		duplicateMap[rowString] = true
	}
}