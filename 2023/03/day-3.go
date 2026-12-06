package main

import (
	"AdventOfCode/2023/utils"
	"fmt"
	"strconv"
	"unicode"
)

func isInt(char byte) bool {
	return unicode.IsDigit(rune(char))
}

func isNonPeriodSymbol(r rune) bool {
	return r != '.' && !unicode.IsDigit(r)
}

func getFullPartNumber(line string, partNumberIndex int) int {
	if !isInt(line[partNumberIndex]) {
		panic("Starting from a non-digit character!")
	}

	leftmostIndex := partNumberIndex
	rightmostIndex := partNumberIndex

	// Find the leftmost index of the part number.
	for i := partNumberIndex - 1; i >= 0; i-- {
		if !isInt(line[i]) {
			break
		}

		leftmostIndex = i
	}

	// Then find the rightmost index of the part number.
	for i := partNumberIndex + 1; i < len(line); i++ {
		if !isInt(line[i]) {
			break
		}

		rightmostIndex = i
	}

	if rightmostIndex == len(line)-1 {
		partNumber, err := strconv.Atoi(line[leftmostIndex:])
		utils.PanicIfNotNil(err)

		return partNumber
	}

	partNumber, err := strconv.Atoi(line[leftmostIndex : rightmostIndex+1])
	utils.PanicIfNotNil(err)

	return partNumber
}

func findAdjacentPartNumbers(lines []string, symRow, symCol int) []int {
	var partNumbers []int
	symLine := lines[symRow]

	// Check adjacent part numbers on current line.
	// Left.
	if symCol > 0 && isInt(symLine[symCol-1]) {
		partNumbers = append(partNumbers, getFullPartNumber(symLine, symCol-1))
	}

	// Right.
	if symCol < len(symLine)-1 && isInt(symLine[symCol+1]) {
		partNumbers = append(partNumbers, getFullPartNumber(symLine, symCol+1))
	}

	if symRow != 0 {
		prevLine := lines[symRow-1]
		prevLineLength := len(prevLine)

		// Top.
		if symCol < prevLineLength && isInt(prevLine[symCol]) {
			partNumbers = append(partNumbers, getFullPartNumber(prevLine, symCol))
		} else {
			// If top is an int, then top-left and top-right will either be parsed or
			// not parsed if non-int. (Here, top is not an int.)

			// Top-left.
			if symCol < prevLineLength && isInt(prevLine[symCol-1]) {
				partNumbers = append(partNumbers, getFullPartNumber(prevLine, symCol-1))
			}

			// Top-right.
			if symCol+1 < prevLineLength && isInt(prevLine[symCol+1]) {
				partNumbers = append(partNumbers, getFullPartNumber(prevLine, symCol+1))
			}
		}
	}

	if symRow < len(lines)-1 {
		nextLine := lines[symRow+1]
		nextLineLength := len(nextLine)

		// Bottom with the same pattern as top check.
		if symCol < nextLineLength && isInt(nextLine[symCol]) {
			partNumbers = append(partNumbers, getFullPartNumber(nextLine, symCol))
		} else {
			// Bottom-left.
			if symCol < nextLineLength && isInt(nextLine[symCol-1]) {
				partNumbers = append(partNumbers, getFullPartNumber(nextLine, symCol-1))
			}

			// Bottom-right.
			if symCol+1 < nextLineLength && isInt(nextLine[symCol+1]) {
				partNumbers = append(partNumbers, getFullPartNumber(nextLine, symCol+1))
			}
		}
	}

	return partNumbers
}

func findPartNumberSum(lines []string) int {
	var sum int

	for row, line := range lines {
		for col, char := range line {
			if isNonPeriodSymbol(char) {
				sum += sumOf(findAdjacentPartNumbers(lines, row, col))
			}
		}
	}

	return sum
}

func findGearRatioSum(lines []string) int {
	var sum int

	for row, line := range lines {
		for col, char := range line {
			if char == '*' {
				if partNumbers := findAdjacentPartNumbers(lines, row, col); len(partNumbers) == 2 {
					sum += partNumbers[0] * partNumbers[1]
				}
			}
		}
	}

	return sum
}

func sumOf(nums []int) int {
	var sum int

	for _, n := range nums {
		sum += n
	}

	return sum
}

func main() {
	lines := utils.ReadAllLines("./03/input.txt")
	fmt.Println(findPartNumberSum(lines))
	fmt.Println(findGearRatioSum(lines))
}
