package day1

import (
	"advent-of-code-go/util"
	"sort"
	"strconv"
)

const day = "2026/day1"

var inputFile string

func Solve(easy bool) (name string, res int, err error) {
	name = day
	setInput(easy)
	lines, err := util.ReadStringList(inputFile)
	if err != nil {
		return
	}

	var firstNums []int
	for _, line := range lines {
		first, err := strconv.Atoi(line)
		if err != nil {
			return name, 0, err
		}

		firstNums = append(firstNums, first)
	}

	res, err = partOne(firstNums, true)

	return
}

func setInput(easy bool) {
	if easy {
		inputFile = day + "/" + util.InputFileEasy
	} else {
		inputFile = day + "/" + util.InputFileFull
	}
}

type Result struct {
	number int
	freq   int
}

func partOne(nums []int, isPartTwo bool) (int, error) {
	freqMap := make(map[int]int)
	for _, num := range nums {
		freqMap[num]++
	}

	var res []Result
	for num, freq := range freqMap {
		res = append(res, Result{
			number: num,
			freq:   freq,
		})
	}

	sort.Slice(res, func(i, j int) bool {
		return res[i].freq > res[j].freq
	})

	if !isPartTwo {
		return res[0].number * res[1].number * res[2].number, nil
	}
	return res[len(res)-1].number * res[len(res)-2].number * res[len(res)-3].number, nil
}
