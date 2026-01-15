# Simple text completion/editing/auto-correction tool

## Description
The program reads a text file(eg sample.txt), applies several text transformations (case conversion, number conversion, punctuation fomatting, and grammar corrections), and writes the result to an output file.

## Usage
go run . sample.txt result.txt

## Features
- Hexadecimal and binary conversion
- Word case transformations
- Punctuation formatting
- Quote formatting
- Article correction (a → an)

## Testing
go test .

## Program structure
- utils/ -> Folder containing utility functions - from piscine-go repo & new util functions
- processInput.go -> File containing the logic that recieves input string & transform it based on action commands within the string.
- main.go -> Entry point of the program that reads file input, calls processInput & writes the result to another file
- processInput__test.go -> Contains tabled tests for the program using examples from the program requirements
- sample.txt -> input file
- result.txt -> output file
- go.mod
- README.md

## Behaviour
i) The program reads content of the input file

ii) Splits the input string into a "sentence" string slice.

    "Words" in the "sentence" string slice are separated under these conditions : 

        - Items between spaces
        - Items starting with "(" and ending in ")"

iii) The sentence slice is looped over & in in each iteration utility functions are called & their transformations pushed to another result slice

iv) The result slice is then joined & ready to be written to a file

v) The joined result string is the written to the result.txt file

