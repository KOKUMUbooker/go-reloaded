package main

import (
	"os"
	"io/fs"
	"fmt"
	"strings"
	"strconv"

	"go-reloaded/utils"
)

func main() {
	if len(os.Args) < 3 {
		return
	}

	inDir := os.Args[1]
	
	root := os.DirFS(".")

	input, err := fs.ReadFile(root, inDir)
	if err != nil {
		fmt.Println("Error occurred while reading file : ", err)
		return
	}
	
	// 1. Split sentence into words with space as separator
	sentence := utils.Split(string(input))

	// 2. Initialize string array for the result
	res := []string{}

	// Stack used to help track whether ' mark is the opening or closing
	quotesStack := []string{}

	// 3. Loop through array of words, looking for mod keys & if found call utility functions on the previous word
	for i, word := range sentence {
		if i == 0 && utils.IsActionCmd(word) {
			continue
		}

		if len(word) > 1 && utils.StartsWithPunctuation(word) && len(res) > 0 {
			wordR := []rune(word)
			punctuation := string(wordR[0])
			prev := res[len(res)-1]
			res[len(res)-1] = prev + punctuation
			res = append(res, string(wordR[1:]))
			continue
		}

		if (utils.IsPunctuation(word) || utils.IsGroupOfPunctuations(word)) && len(res) > 0 {
			prev := res[len(res)-1]
			res[len(res)-1] = prev + word
			continue
		}

		if (word == "a" || word == "A") && i < len(sentence)-1 && utils.StartsWithVowel(sentence[i+1]) {
			res = append(res, word+"n")
			continue
		}

		if word == "'" && len(quotesStack) == 0 && i < len(sentence)-1 { // Means its an opening ' punctuation
			next := sentence[i+1]
			sentence[i+1] = "'" + next
			quotesStack = append(quotesStack, word)
			continue
		}

		if word == "'" && len(quotesStack) > 0 && i != 0 { // Means its an closing ' punctuation
			prev := res[len(res)-1]
			res[len(res)-1] = prev + "'"
			quotesStack = []string{} 
			continue
		}
		
		if !utils.IsActionCmd(word) {
			res = append(res, word)
			continue
		}

		lastResI := len(res)-1 
		prev := res[lastResI]
		switch word {
		case "(hex)":
			nS := utils.AtoiBase(prev,"0123456789ABCDEF")
			updatedVal := strconv.Itoa(nS)
			res[lastResI] = updatedVal;
			continue
		case "(bin)":
			n := utils.AtoiBase(prev,"01")
			updatedVal := strconv.Itoa(n)
			res[lastResI] = updatedVal;
			continue
		case "(up)":
			res[lastResI] = utils.ToUpper(prev);
			continue
		case "(low)":
			res[lastResI] = utils.ToLower(prev);
			continue
		case "(cap)":
			res[lastResI] = utils.Capitalize(prev);
			continue
		}

		lPrefix := "(low,"
		uPrefix := "(up,"
		cPrefix := "(cap,"
		if strings.HasPrefix(word, lPrefix) {
			utils.HandleParametizedAction(word, lPrefix, res, utils.ToLower)
			continue
		} else if strings.HasPrefix(word, uPrefix) {
			utils.HandleParametizedAction(word, uPrefix, res, utils.ToUpper)
			continue
		} else if strings.HasPrefix(word, cPrefix) {
			utils.HandleParametizedAction(word, cPrefix, res, utils.Capitalize)
			continue
		}

	}

	// 4. Join the result string with space as separator
	joinedRes := strings.Join(res," ")

	// 5. Write joined result to file
	outDir := os.Args[2]
	file, err := os.Create(outDir)
    if err != nil {
        fmt.Println("Error creating file:", err)
        return
    }
    defer file.Close() // Freee resource

    // Write a string to the file
    _, err = file.WriteString(joinedRes)
    if err != nil {
        fmt.Println("Error writing to file:", err)
        return
    }
}

