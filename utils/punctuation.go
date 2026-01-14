package utils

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

func StartsWithPunctuation(s string) bool {
	sR := []rune(s)
	if sR[0] > 0 && IsPunctuation(string(sR[0])) {
		return true
	}
	return false
}
