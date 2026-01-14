package utils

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
