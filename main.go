package main

import (
	"fmt"
	"os"
)

func main() {
	fileName := os.Args[1]
	fmt.Println("File name passed as argument:", fileName)

	file, err := os.Open(fileName)
	if err != nil {
		fmt.Println("Error opening file:", err)
		os.Exit(1) // Exit the program with a non-zero status code to indicate an error
	}
	fmt.Println("File opened successfully:", fileName)

	fileContent, err := os.ReadFile(fileName)
	if err != nil {
		fmt.Println("Error reading file:", err)
		os.Exit(1) // Exit the program with a non-zero status code to indicate an error
	}
	fmt.Println("File read successfully:", fileName)

	fmt.Println("File content:", string(fileContent))

	defer file.Close()
}
