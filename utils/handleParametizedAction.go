package utils

import "strings"

type handler func (s string) string
func HandleParametizedAction(word,prefix string,res []string,f handler) {
	nS := strings.Trim(word[len(prefix) : len(word)-1], " ")
	n := Atoi(nS)
	lastResI := len(res)-1 
	endI := lastResI - n

	for lastResI >= 0 {
		word := res[lastResI]
		updatedVal := f(word)
		res[lastResI] = updatedVal;
		if lastResI == endI {
			break
		}
		lastResI--
	}
}