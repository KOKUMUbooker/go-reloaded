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
	// outDir := os.Args[2]

	root := os.DirFS(".")

	input, err := fs.ReadFile(root, inDir)
	if err != nil {
		fmt.Println("Error occured while reading file : ", err)
		return
	}

	// 1. Split sentence into words with space as separator
	sentence := utils.Split(string(input))

	fmt.Println("Sentence Arr before ", len(sentence), " : ", sentence)

	// 2. Initialize string array for the result
	res := []string{}

	// 3. Loop through array of words, looking for mod keys & if found call utility functions on the previous word
	for i, word := range sentence {
		if i == 0 && utils.IsActionCmd(word) {
			continue
		}
		
		if i == 0 {
			res = append(res, word)
			continue
		}

		prevI := i-1
		prev := sentence[prevI]
		switch word {
		case "(hex)":
			n := utils.AtoiBase(prev,"0123456789ABCDEF")
			updatedVal := strconv.Itoa(n)
			res = append(res, updatedVal)
			continue
		case "(bin)":
			n := utils.AtoiBase(prev,"01")
			updatedVal := strconv.Itoa(n)
			res = append(res, updatedVal)
			continue
		case "(up)":
			updatedVal := utils.ToUpper(prev)
			res = append(res, updatedVal)
			continue
		case "(low)":
			updatedVal := utils.ToLower(prev)
			res = append(res, updatedVal)
			continue
		case "(cap)":
			updatedVal := utils.Capitalize(prev)
			res = append(res, updatedVal)
			continue
		default:
		}

		lPrefix := "(low,"
		uPrefix := "(up,"
		cPrefix := "(cap,"
		if strings.HasPrefix(word, lPrefix) {
			nS := strings.Trim(word[len(lPrefix) : len(word)-1], " ")
			n := utils.Atoi(nS)
			endI := i - n

			for prevI >= 0 {
				word := sentence[prevI]
				sentence[prevI] = utils.ToLower(word)
				res = append(res, sentence[prevI])
				if prevI == endI {
					break
				}
				prevI--
			}
			continue
		} else if strings.HasPrefix(word, uPrefix) {
			nS := strings.Trim(word[len(lPrefix) : len(word)-1], " ")
			n := utils.Atoi(nS)
			endI := i - n

			for prevI >= 0 {
				sentence[prevI] = utils.ToUpper(word)
				res = append(res, sentence[prevI])
				if prevI == endI {
					break
				}
				prevI--
			}
			continue
		} else if strings.HasPrefix(word, cPrefix) {
			nS := strings.Trim(word[len(lPrefix) : len(word)-1], " ")
			n := utils.Atoi(nS)
			endI := i - n

			for prevI >= 0 {
				sentence[prevI] = utils.ToUpper(word)
				res = append(res, sentence[prevI])
				if prevI == endI {
					break
				}
				prevI--
			}
			continue
		}

		res = append(res, word)
	}

	fmt.Println("Sentence Arr after ", len(sentence), " : ", sentence)

	fmt.Println("Res : ",res)

	// 4. Join the result string with space as separator
}
