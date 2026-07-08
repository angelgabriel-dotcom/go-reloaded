package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Println("Usage: go run . sample.txt result.txt")
		return
	}
	input := os.Args[1]
	output := os.Args[2]

	data, err := os.ReadFile(input)
	if err != nil {
		fmt.Println("Error: Reading File", err)
	}
	result := string(data)
	result = calling(result)

	err = os.WriteFile(output, []byte(result), 0644)
	if err != nil {
		fmt.Println("Error: Writing File", err)
	}
	fmt.Println("Sucessful Check your result.txt")
}
