package main

import (
	"AdventOfCode/2023/utils"
	"fmt"
	"strconv"
	"strings"
)

var intNames = []string{"one", "two", "three", "four", "five", "six", "seven", "eight", "nine"}

const MIN_INT_NAME_LENGTH = 3

func findFirstIntChar(line string) byte {
	for i := 0; i < len(line); i++ {
		if isInt(line[i]) {
			return line[i]
		}
	}

	panic("Unable to find the first int!")
}

func findLastIntChar(line string) byte {
	for i := len(line) - 1; i >= 0; i-- {
		if isInt(line[i]) {
			return line[i]
		}
	}

	panic("Unable to find the last int!")
}

// Part 2
func findFirstIntOrIntStringChar(line string) byte {
	for i := 0; i < len(line); i++ {
		if isInt(line[i]) {
			return line[i]
		}

		if i+1 >= MIN_INT_NAME_LENGTH {
			if intMatch := findIntNameIn(line[0 : i+1]); intMatch != -1 {
				intAsString := strconv.FormatInt(int64(intMatch), 10)

				return intAsString[0]
			}
		}
	}

	panic("Unable to find the first calibration value!")
}

func findLastIntOrIntStringChar(line string) byte {
	for i := len(line) - 1; i >= 0; i-- {
		if isInt(line[i]) {
			return line[i]
		}

		if len(line)-i >= MIN_INT_NAME_LENGTH {
			if intMatch := findIntNameIn(line[i:]); intMatch != -1 {
				intAsString := strconv.FormatInt(int64(intMatch), 10)

				return intAsString[0]
			}
		}
	}

	panic("Unable to find the last calibration value!")
}

func findCalibrationValue(line string) int {
	first := findFirstIntChar(line)
	last := findLastIntChar(line)

	value, err := strconv.Atoi(string([]byte{first, last}))
	utils.PanicIfNotNil(err)

	return value
}

func findCalibrationValue2(line string) int {
	first := findFirstIntOrIntStringChar(line)
	last := findLastIntOrIntStringChar(line)

	value, err := strconv.Atoi(string([]byte{first, last}))
	utils.PanicIfNotNil(err)

	return value
}

type CalibrationFinder func(string) int

func findSumOfCalibrationValues(lines []string, findCalibrationValueFn CalibrationFinder) int {
	sum := 0

	for _, line := range lines {
		sum += findCalibrationValueFn(line)
	}

	return sum
}

func isInt(char byte) bool {
	_, err := strconv.Atoi(string(char))

	return err == nil
}

func findIntNameIn(source string) int {
	for i, intName := range intNames {
		if strings.Contains(source, intName) {
			return i + 1
		}
	}

	return -1
}

func main() {
	lines1 := utils.ReadAllLines("./01/input.txt")
	solution1 := findSumOfCalibrationValues(lines1, findCalibrationValue)
	fmt.Println(solution1)

	lines2 := utils.ReadAllLines("./01/input-2.txt")
	solution2 := findSumOfCalibrationValues(lines2, findCalibrationValue2)
	fmt.Println(solution2)
}
