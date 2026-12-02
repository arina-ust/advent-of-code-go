package day2

import (
	"advent-of-code-go/util"
	"sort"
	"strings"
)

const day = "2026/day2"

var inputFile string

var distancesFromR = map[rune]int{'r': 6, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
var distancesFromO = map[rune]int{'r': 5, 'o': 6, 'y': 1, 'g': 2, 'b': 3, 'v': 4}
var distancesFromY = map[rune]int{'r': 4, 'o': 5, 'y': 6, 'g': 1, 'b': 2, 'v': 3}
var distancesFromG = map[rune]int{'r': 3, 'o': 4, 'y': 5, 'g': 6, 'b': 1, 'v': 2}
var distancesFromB = map[rune]int{'r': 2, 'o': 3, 'y': 4, 'g': 5, 'b': 6, 'v': 1}
var distancesFromV = map[rune]int{'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6}

var distances = map[rune]map[rune]int{
	'r': distancesFromR, 'o': distancesFromO, 'y': distancesFromY, 'g': distancesFromG, 'b': distancesFromB, 'v': distancesFromV,
}

func Solve(easy bool) (name string, res int, err error) {
	name = day
	setInput(easy)
	lines, err := util.ReadStringList(inputFile)
	if err != nil {
		return
	}
	program := lines[0]

	//distance := partOne(program)

	newProgram := partTwo(program)
	distance := partOne(newProgram)

	res, err = distance, nil

	return
}

func setInput(easy bool) {
	if easy {
		inputFile = day + "/" + util.InputFileEasy
	} else {
		inputFile = day + "/" + util.InputFileFull
	}
}

func partOne(program string) int {
	distance := 0
	previousInstruction := 'r'
	for _, ch := range program {
		d := distances[previousInstruction]
		distance += d[ch]
		previousInstruction = ch
	}
	return distance
}

type Result struct {
	char  rune
	count int
}

func partTwo(program string) string {
	countWaypoints := make(map[rune]int)
	for _, ch := range program {
		countWaypoints[ch]++
	}
	var counts []Result
	for k, v := range countWaypoints {
		counts = append(counts, Result{
			char:  k,
			count: v,
		})
	}
	sort.Slice(counts, func(i, j int) bool {
		distnaceI := distancesFromR[counts[i].char]
		distnaceJ := distancesFromR[counts[j].char]
		return distnaceI > distnaceJ
	})

	var result strings.Builder
	for _, r := range counts {
		result.WriteString(strings.Repeat(string(r.char), countWaypoints[r.char]))
	}
	return result.String()
}
