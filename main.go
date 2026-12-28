package main

import (
	"bufio"
	"errors"
	"fmt"
	"log"
	"os"
	//"strings"
)

func main() {
	filename := ""
	fmt.Print("Enter a filename: ")
	fmt.Scan(&filename)

	_, err := os.Stat(filename)
	if errors.Is(err, os.ErrNotExist) {
		fmt.Println("File does not exist")
		log.Fatal(err)
		os.Exit(0)
	}

	file, err := os.OpenFile(filename, os.O_RDWR, 0755)
	if err != nil {
		log.Fatal(err)
		fmt.Println("Error opening file: %w", err)
		os.Exit(0)
	}
	defer file.Close()

	pipe := "|"
	numofpipes := 0
	numoflines := 0

	scanner := bufio.NewScanner(file)

	for scanner.Scan() {
		line := scanner.Text()
		numoflines += 1
		for i := 0; i < len(line); i++ {
			if string(line[i]) == pipe {
				numofpipes += 1
			}
		}
		fmt.Println("number of lines: ", numoflines)
		fmt.Println("number of pipes: ", numofpipes)
		numofpipes = 0
	}
}
