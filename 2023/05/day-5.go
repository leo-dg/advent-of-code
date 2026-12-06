package main

import (
	"AdventOfCode/2023/utils"
	"fmt"
	"strconv"
	"strings"
	"unicode"
)

type MappersByMaxValue = map[int]func(int) int

func parseIntsString(intsString string) []int {
	intStrings := strings.Split(strings.TrimSpace(intsString), " ")
	ints := make([]int, len(intStrings))

	for i, intString := range intStrings {
		parsedInt, err := strconv.Atoi(intString)
		utils.PanicIfNotNil(err)

		ints[i] = parsedInt
	}

	return ints
}

func getSeeds(line string) []int {
	colonPos := strings.Index(line, ":")

	if colonPos == -1 {
		panic("Couldn't find colon.")
	}

	seeds := parseIntsString(line[colonPos+1:])

	return seeds
}

func getMappings(lines []string) {
	var mapDelimPositions []int

	// Find the line numbers of map label text.
	for i, line := range lines {
		if i == 0 {
			continue
		}

		if len(line) > 0 && unicode.IsLetter(rune(line[0])) {
			mapDelimPositions = append(mapDelimPositions, i)
		}
	}

	// var mappings [][]int

	for i, mapDelimPos := range mapDelimPositions {
		if i == len(mapDelimPositions)-1 {
			break
		}

		nextDelimPos := mapDelimPositions[i+1]

		instructionLines := lines[mapDelimPos+1 : nextDelimPos-1]
		fmt.Println(strings.Join(instructionLines, ","))
	}

}

func main() {
	lines := utils.ReadAllLines("./05/input.txt")

	// seeds := getSeeds(lines[0])

	getMappings(lines)
}
