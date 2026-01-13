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
	fmt.Println("Input : ", string(input))

	// 1. Split sentence into words with space as separator
	sentence := utils.Split(string(input))

	fmt.Println()
	fmt.Println("Sentence Arr ", len(sentence), " : ", sentence)

	// 2. Initialize string array for the result
	res := []string{}

	// 3. Loop through array of words, looking for mod keys & if found call utility functions on the previous word
	for i, word := range sentence {
		if i == 0 {
			res = append(res, word)
			continue
		}

		prevI := i-1
		prev := sentence[prevI]
		switch word {
		case "(hex)":
			n := utils.AtoiBase(prev,"0123456789ABCDEF")
			sentence[prevI] = strconv.Itoa(n)
			res = append(res, sentence[prevI])
			continue
		case "(bin)":
			n := utils.AtoiBase(prev,"01")
			sentence[prevI] = strconv.Itoa(n)
			res = append(res, sentence[prevI])
			continue
		case "(up)":
			sentence[prevI] = utils.ToUpper(prev)
			res = append(res, sentence[prevI])
			continue
		case "(low)":
			sentence[prevI] = utils.ToLower(prev)
			res = append(res, sentence[prevI])
			continue
		case "(cap)":
			sentence[prevI] = utils.Capitalize(prev)
			res = append(res, sentence[prevI])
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


	}

	fmt.Println("Res : ",res)

	// 4. Join the result string with space as separator
}
