package main

import (
	"AdventOfCode/2023/utils"
	"fmt"
	"strconv"
	"strings"
)

const (
	MAX_RED   = 12
	MAX_GREEN = 13
	MAX_BLUE  = 14
)

type Round struct {
	red   int
	blue  int
	green int
}

func getGameId(game string) int {
	idStr := strings.Split(game, " ")[1]
	id, err := strconv.Atoi(idStr)

	utils.PanicIfNotNil(err)

	return id
}

func getCubeSet(setString string) (string, int) {
	drawnAndColour := strings.Split(strings.Trim(setString, " "), " ")
	drawn, err := strconv.Atoi(drawnAndColour[0])

	utils.PanicIfNotNil(err)

	return drawnAndColour[1], drawn
}

func getRound(roundStr string) Round {
	setsStrings := strings.Split(strings.Trim(roundStr, " "), ",")

	drawnCubesByColours := make(map[string]int)

	for _, setStr := range setsStrings {
		colour, drawn := getCubeSet(setStr)
		drawnCubesByColours[colour] = drawn
	}

	return Round{
		red:   drawnCubesByColours["red"],
		green: drawnCubesByColours["green"],
		blue:  drawnCubesByColours["blue"],
	}
}

func getRounds(rawRoundsString string) []Round {
	roundsStrings := strings.Split(rawRoundsString, ";")
	rounds := make([]Round, len(roundsStrings))

	for i, roundStr := range roundsStrings {
		rounds[i] = getRound(roundStr)
	}

	return rounds
}

func isGamePossible(rounds []Round) bool {
	for _, round := range rounds {
		if round.red > MAX_RED || round.green > MAX_GREEN || round.blue > MAX_BLUE {
			return false
		}
	}

	return true
}

func findImpossibleGames(lines []string) int {
	var idTotal int

	for _, line := range lines {
		gamesAndRounds := strings.Split(line, ":")

		if isGamePossible(getRounds(gamesAndRounds[1])) {
			idTotal += getGameId(gamesAndRounds[0])
		}
	}

	return idTotal
}

func findMaxOfColours(rounds []Round) (red int, green int, blue int) {
	var redMax, greenMax, blueMax int

	for _, round := range rounds {
		if round.red > redMax {
			redMax = round.red
		}

		if round.green > greenMax {
			greenMax = round.green
		}

		if round.blue > blueMax {
			blueMax = round.blue
		}
	}

	return redMax, greenMax, blueMax
}

func findPowerSumOfMinSets(lines []string) int {
	var sum int

	for _, line := range lines {
		rounds := getRounds(strings.Split(line, ":")[1])
		red, green, blue := findMaxOfColours(rounds)
		sum += red * green * blue
	}

	return sum
}

func main() {
	lines := utils.ReadAllLines("./02/input.txt")
	fmt.Println(findImpossibleGames(lines))
	fmt.Println(findPowerSumOfMinSets(lines))
}
