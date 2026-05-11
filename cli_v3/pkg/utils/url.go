package utils

import "strings"

func IsURL(path string) bool {

	return strings.HasPrefix(path, "http://") ||
		strings.HasPrefix(path, "https://")
}