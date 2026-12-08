package main

import (
	"AdventOfCode/2023/utils"
	"fmt"
	"strconv"
	"strings"
)

const MAX_NUM_LEN = 2

// Parses a string of ints delimited by spaces to ints.
func parseIntsString(intsString string) []int {
	intStrings := strings.Split(strings.Trim(intsString, " "), " ")
	var ints []int

	for _, v := range intStrings {
		if len(v) == 0 {
			continue
		}

		actualInt, err := strconv.Atoi(v)
		utils.PanicIfNotNil(err)

		ints = append(ints, actualInt)
	}

	return ints
}

func toFreqByInts(ints []int) map[int]int {
	intsByFreq := make(map[int]int)

	for _, v := range ints {
		intsByFreq[v]++
	}

	return intsByFreq
}

func findPointsForAllCards(lines []string) int {
	colonPos := strings.Index(lines[0], ":")
	pipePos := strings.Index(lines[0], "|")

	total := 0

	for _, line := range lines {
		winningNums := parseIntsString(line[colonPos+1 : pipePos])
		freqByCardNums := toFreqByInts(parseIntsString(line[pipePos+1:]))
		hits := 0

		// Add up the hits
		for _, winningNum := range winningNums {
			freq := freqByCardNums[winningNum]
			hits += freq
		}

		if hits > 0 {
			total += 1 << (hits - 1)
		}
	}

	return total
}

func findTotalCardsForCard(cardIndex int, winsByCard map[int]int) int {
	total := 1
	wins := winsByCard[cardIndex]

	for i := cardIndex + 1; i <= cardIndex+wins; i++ {
		totalForCardAhead := findTotalCardsForCard(i, winsByCard)
		total += totalForCardAhead
	}

	return total
}

func findTotalScratchcards(lines []string) int {
	colonPos := strings.Index(lines[0], ":")
	pipePos := strings.Index(lines[0], "|")

	winsByCard := make(map[int]int, len(lines))

	// Find the wins per card.
	for cardIndex, line := range lines {
		winningNums := parseIntsString(line[colonPos+1 : pipePos])
		freqByCardNums := toFreqByInts(parseIntsString(line[pipePos+1:]))
		hits := 0

		for _, winningNum := range winningNums {
			freq := freqByCardNums[winningNum]
			hits += freq
		}

		winsByCard[cardIndex] = hits
	}

	total := 0

	// Find the scratchcards won per card.
	for cardIndex, _ := range winsByCard {
		total += findTotalCardsForCard(cardIndex, winsByCard)
	}

	return total
}

func printMap(m map[int]int) {
	for k, v := range m {
		fmt.Printf("%d -> %d\n", k+1, v)
	}
}

func main() {
	lines := utils.ReadAllLines("./04/input.txt")
	// fmt.Println(findPointsForAllCards(lines))

	fmt.Println(findTotalScratchcards(lines))
}
