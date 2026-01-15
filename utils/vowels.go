package utils

func IsVowel(s rune) bool {
	isLowerVowel := s == 'a' || s == 'e' || s == 'i' || s == 'o' || s == 'u' 
	isUpperVowel := s == 'A' || s == 'E' || s == 'I' || s == 'O' || s == 'U' 
	return isLowerVowel || isUpperVowel
}

func StartsWithVowel(s string) bool {
	sR := []rune(s)
	if sR[0] > 0 && IsVowel(sR[0]) {
		return true
	}
	return false
}
