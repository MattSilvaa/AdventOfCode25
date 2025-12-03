package main

import (
	"bufio"
	"fmt"
	"os"
	"strconv"
)

func main() {
	input, err := readInput("one/input.txt")
	if err != nil {
		fmt.Fprintf(os.Stderr, "Error reading input: %v\n", err)
		os.Exit(1)
	}

	fmt.Println("Solution", solvePartOne(input))
	fmt.Println("Solution", solvePartTwo(input))
}

func readInput(filename string) ([]string, error) {
	file, err := os.Open(filename)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func solvePartOne(lines []string) int {
	currLocation := 50
	numOfZeroes := 0
	for _, line := range lines {
		letter := line[:1] // We know the first character is always a letter, L or R
		number := line[1:] // The rest is the number of clicks

		num, err := strconv.Atoi(number)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting number: %v\n", err)
			continue
		}

		if letter == "L" {
			currLocation = ((currLocation - num) % 100+ 100) % 100
		} else {
			currLocation = (currLocation + num) % 100
		}

		if currLocation == 0 {
			numOfZeroes++
		}
	}

	return numOfZeroes
}

func solvePartTwo(lines []string) int {
	currLocation := 50
	numOfZeroes := 0
	for _, line := range lines {
		letter := line[:1]
		number := line[1:]

		num, err := strconv.Atoi(number)
		if err != nil {
			fmt.Fprintf(os.Stderr, "Error converting number: %v\n", err)
			continue
		}

		if letter == "L" {
			if currLocation == 0 {
				numOfZeroes += num / 100
			} else if num >= currLocation {
				numOfZeroes += 1 + (num-currLocation)/100
			}
			currLocation = ((currLocation - num) % 100 + 100) % 100
		} else {
			if num >= 100-currLocation {
				numOfZeroes += 1 + (num+currLocation-100)/100
			}
			currLocation = (currLocation + num) % 100
		}
	}

	return numOfZeroes
}