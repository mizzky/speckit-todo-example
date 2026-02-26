package main

import "strings"

func isValidTitle(title string) bool {
	return strings.TrimSpace(title) != ""
}
