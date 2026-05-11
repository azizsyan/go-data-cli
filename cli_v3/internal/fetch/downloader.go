package fetch

import (
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
)

func DownloadFile(url string) (string, error) {

	tempFile := "processed/temp/temp_dataset.csv"

	response, err := http.Get(url)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()

	contentType := response.Header.Get("Content-Type")

	if strings.Contains(contentType, "text/html") {

		if strings.Contains(url, "kaggle.com") {

			return "", errors.New(
				"Kaggle dataset pages are not directly supported.\n\n" +
					"Please use:\n" +
					"- downloaded CSV files\n" +
					"- GitHub raw CSV links\n" +
					"- direct CSV URLs",
			)
		}

		if strings.Contains(url, "drive.google.com") {

			return "", errors.New(
				"Google Drive preview links are not fully supported.\n\n" +
					"Please use:\n" +
					"- public direct-download CSV links\n" +
					"- local CSV files\n" +
					"- GitHub raw CSV links",
			)
		}

		return "", errors.New(
			"Detected webpage instead of CSV file.\n\n" +
				"Please provide:\n" +
				"- direct CSV URLs\n" +
				"- GitHub raw CSV links\n" +
				"- local CSV files",
		)
	}

	outFile, err := os.Create(tempFile)
	if err != nil {
		return "", err
	}
	defer outFile.Close()

	_, err = io.Copy(outFile, response.Body)
	if err != nil {
		return "", err
	}

	return tempFile, nil
}
