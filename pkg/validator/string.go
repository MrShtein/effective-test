package validator

import "strings"

func IsEmptyString(s string) bool {
	return s == ""
}

func HasEdgeSpaces(s string) bool {
	return s != strings.TrimSpace(s)
}

func IsBlankString(s string) bool {
	return strings.TrimSpace(s) == ""
}

func IsLongerThan(s string, maxLength int) bool {
	return len([]rune(s)) > maxLength
}
