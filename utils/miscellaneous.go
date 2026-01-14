package utils

import "strings"

func IsPunctuation(s string) bool {
	return s == "." || s == "," || s == "!" || s == "?" || s == ":" || s == ";"
}

func IsGroupOfPunctuations(s string) bool {
	hasGroup := true
	for _, r := range s {
		if !IsPunctuation(string(r)) {
			return false
		}
	}

	return hasGroup;
}

func IsActionCmd(word string) bool {
	if strings.HasPrefix(word, "(up") {
		return true
	}

	if strings.HasPrefix(word, "(low") {
		return true
	}

	if strings.HasPrefix(word, "(cap") {
		return true
	}

	if strings.HasPrefix(word, "(hex)") {
		return true
	}

	if strings.HasPrefix(word, "(bin)") {
		return true
	}

	return false
}