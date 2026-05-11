package csv

import (
	"fmt"
	"os"
	"time"
)

func WriteHistoryLog(
	operations []string,
	input string,
	output string,
) {

	location, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		fmt.Println("Error loading timezone:", err)
		return
	}

	currentTime := time.Now().In(location)

	logFile := "history.log"

	file, err := os.OpenFile(
		logFile,
		os.O_APPEND|os.O_CREATE|os.O_WRONLY,
		0644,
	)

	if err != nil {
		fmt.Println("Error opening log file:", err)
		return
	}

	defer file.Close()

	logEntry := "========================================\n"

	logEntry += fmt.Sprintf(
		"[%s WIB]\n",
		currentTime.Format("2006-01-02 15:04"),
	)

	logEntry += "Operation:\n"

	for _, op := range operations {
		logEntry += fmt.Sprintf("- %s\n", op)
	}

	logEntry += "\n"

	logEntry += fmt.Sprintf("Input:\n%s\n\n", input)

	logEntry += fmt.Sprintf("Output:\n%s\n", output)

	logEntry += "\n========================================\n\n"

	file.WriteString(logEntry)
}