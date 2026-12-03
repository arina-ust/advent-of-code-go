package day3

import (
	"advent-of-code-go/util"
)

const day = "2026/day3"

var inputFile string

func Solve(easy bool) (name string, res int, err error) {
	name = day
	setInput(easy)
	grid, err := util.ReadRuneGrid(inputFile)
	if err != nil {
		return
	}

	count := partOne(grid)

	res, err = count, nil

	return
}

func setInput(easy bool) {
	if easy {
		inputFile = day + "/" + util.InputFileEasy
	} else {
		inputFile = day + "/" + util.InputFileFull
	}
}

type Tree struct {
	x int
	y int
}

func partOne(grid [][]rune) int {
	var trees []Tree
	for i, row := range grid {
		for j, point := range row {
			if point == '#' {
				trees = append(trees, Tree{
					x: j,
					y: i,
				})
			}
		}
	}

	count := 0
	for i := 0; i < len(trees); i++ {
		tree := trees[i]
		for j := i + 1; j < len(trees); j++ {
			candidate := trees[j]
			var cand2, cand3 rune
			if tree.y == candidate.y {
				diff := candidate.x - tree.x
				nextCoord := tree.y + diff
				if nextCoord >= len(grid) {
					continue
				}
				cand2 = grid[nextCoord][tree.x]
				cand3 = grid[nextCoord][candidate.x]
			} else {
				continue
			}
			if cand2 == '#' && cand3 == '#' {
				count++
			}
		}
	}
	return count
}
