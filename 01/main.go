package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

const startingPos = 50

func main() {
	file, err := os.Open("./data/input.txt")
	if err != nil {
		fmt.Printf("Error: %v while opening file", err)
	}

	defer file.Close()
	r := bufio.NewReader(file)

	input := []string{}

	for {
		line, _, err := r.ReadLine()
		if len(line) > 0 {
			input = append(input, string(line))
		}
		if err != nil {
			break
		}
	}

	fmt.Printf("Total codes in input slice: %v \n", len(input))
	fmt.Printf("Dial starts at pos: %v \n", startingPos)

	result := countZeros(input)

	fmt.Printf("Total No. of times dial is left pointing at 0: %v \n", result)
}

func countZeros(input []string) int {

	result := 0
	previousPos := 50

	for _, code := range input {

		currentOperation := 0

		fmt.Printf("========= Starting Iteration with previous position: %v ========= \n", previousPos)

		if string(code[0]) == "L" {
			operationInt, err := strconv.ParseInt(code[1:], 10, 64)
			if err != nil {
				fmt.Printf("Failed to convert left hand operation with code %v to int64", code)

			}

			currentOperation = -1 * int(operationInt)
			fmt.Printf("Converted operation to int %v \n", currentOperation)
		}

		if string(code[0]) == "R" {
			operationInt, err := strconv.ParseInt(code[1:], 10, 64)
			if err != nil {
				fmt.Printf("Failed to convert right hand operation with code %v to int64", code)
			}
			currentOperation = int(operationInt)
			fmt.Printf("Converted operation to int %v \n", currentOperation)
		}

		fmt.Printf("calculating next position with %v + %v \n", previousPos, currentOperation)
		newPos := (previousPos + currentOperation) % 100
		if newPos < 0 {
			newPos = 100 + newPos
		}
		fmt.Printf("next position calculated as %v \n", newPos)

		if newPos == 0 {
			result += 1
			fmt.Printf("count increased as new position equals %v \n", newPos)
		}

		previousPos = newPos
		fmt.Printf("========= Ending Iteration with previous position: %v ========= \n", previousPos)
	}

	return result
}
