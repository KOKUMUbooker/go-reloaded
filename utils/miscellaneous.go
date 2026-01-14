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

func IsVowel(s rune) bool {
	return s == 'a' || s == 'e' || s == 'i' || s == 'o' || s == 'u' 
}

func StartsWithVowel(s string) bool {
	sR := []rune(s)
	if sR[0] > 0 && IsVowel(sR[0]) {
		return true
	}
	return false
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