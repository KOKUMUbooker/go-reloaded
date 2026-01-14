package main

import (
	"os"
	"io/fs"
	"fmt"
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
	
	result := ProcessInput(string(input))

	// Write result to file
	outDir := os.Args[2]
	file, err := os.Create(outDir)
    if err != nil {
        fmt.Println("Error creating file:", err)
        return
    }
    defer file.Close() // Freee resource

    _, err = file.WriteString(result)
    if err != nil {
        fmt.Println("Error writing to file:", err)
        return
    }
}

