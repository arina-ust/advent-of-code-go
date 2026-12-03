package day3

import (
	"advent-of-code-go/util"
	"math"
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

	//count := partOne(grid)
	count := partTwo(grid)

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

func (t *Tree) distance(t2 *Tree) float64 {
	expr := math.Pow(float64(t2.x-t.x), 2) + math.Pow(float64(t2.y-t.y), 2)
	return math.Sqrt(expr)
}

func (t *Tree) isTheSameTree(two *Tree) bool {
	return t.x == two.x && t.y == two.y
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

type Square struct {
	one   *Tree
	two   *Tree
	three *Tree
	four  *Tree
}

func (s *Square) isSquare() bool {
	distOneTwo := s.one.distance(s.two)
	distTwoThree := s.two.distance(s.three)
	distThreeFour := s.three.distance(s.four)
	distFourOne := s.four.distance(s.one)
	distDiagOne := s.one.distance(s.three)
	distDiagTwo := s.two.distance(s.four)
	distances := [6]float64{distOneTwo, distTwoThree, distThreeFour, distFourOne, distDiagOne, distDiagTwo}

	seen := map[float64]bool{}
	for _, v := range distances {
		seen[v] = true
	}
	return len(seen) == 2
}

func partTwo(grid [][]rune) int {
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

	var found []Square
	for i := 0; i < len(trees); i++ {
		tree := trees[i]
		for j := i + 1; j < len(trees); j++ {
			candidate := trees[j]
			var cand2, cand3, cand4, cand5 rune
			var cand2Tree, cand3Tree, cand4Tree, cand5Tree Tree

			diffX := int(math.Abs(float64(candidate.x - tree.x)))
			diffY := int(math.Abs(float64(candidate.y - tree.y)))
			if isValid(tree.y+diffX, grid) && isValid(tree.x-diffY, grid) {
				cand2 = grid[tree.y+diffX][tree.x-diffY]
				cand2Tree = Tree{
					x: tree.x - diffY,
					y: tree.y + diffX,
				}
			} else if isValid(tree.y+diffX, grid) && isValid(tree.x+diffY, grid) {
				cand4 = grid[tree.y+diffX][tree.x+diffY]
				cand4Tree = Tree{
					x: tree.x + diffY,
					y: tree.y + diffX,
				}
			}
			if isValid(candidate.y+diffX, grid) && isValid(candidate.x-diffY, grid) {
				cand3 = grid[candidate.y+diffX][candidate.x-diffY]
				cand3Tree = Tree{
					x: candidate.x - diffY,
					y: candidate.y + diffX,
				}
			} else if isValid(candidate.y+diffX, grid) && isValid(candidate.x+diffY, grid) {
				cand5 = grid[candidate.y+diffX][candidate.x+diffY]
				cand5Tree = Tree{
					x: candidate.x + diffY,
					y: candidate.y + diffX,
				}
			}

			if cand2 == '#' && cand3 == '#' {
				if (tree.x == cand2Tree.x && tree.y == cand2Tree.y) || (tree.x == cand3Tree.x && tree.y == cand3Tree.y) ||
					(candidate.x == cand2Tree.x && candidate.y == cand2Tree.y) || (candidate.x == cand3Tree.x && candidate.y == cand3Tree.y) ||
					(cand3Tree.x == cand2Tree.x && cand3Tree.y == cand2Tree.y) {
					continue
				}

				square := Square{
					one:   &tree,
					two:   &candidate,
					three: &cand2Tree,
					four:  &cand3Tree,
				}
				if square.isSquare() {
					found = append(found, square)
				}
			} else if cand4 == '#' && cand5 == '#' {
				if (tree.x == cand4Tree.x && tree.y == cand4Tree.y) || (tree.x == cand5Tree.x && tree.y == cand5Tree.y) ||
					(candidate.x == cand4Tree.x && candidate.y == cand4Tree.y) || (candidate.x == cand5Tree.x && candidate.y == cand5Tree.y) ||
					(cand4Tree.x == cand5Tree.x && cand4Tree.y == cand5Tree.y) {
					continue
				}

				square := Square{
					one:   &tree,
					two:   &candidate,
					three: &cand4Tree,
					four:  &cand5Tree,
				}
				if square.isSquare() {
					found = append(found, square)
				}
			}
		}
	}

	withoutDuplicates := len(found)
	duplicateIndex := map[int]bool{}
	for i := 0; i < len(found); i++ {
		square := found[i]
		if duplicateIndex[i] {
			continue
		}
		for j := i + 1; j < len(found); j++ {
			candidate := found[j]
			if square.one.isTheSameTree(candidate.one) || square.one.isTheSameTree(candidate.two) || square.one.isTheSameTree(candidate.three) || square.one.isTheSameTree(candidate.four) {
				if square.two.isTheSameTree(candidate.one) || square.two.isTheSameTree(candidate.two) || square.two.isTheSameTree(candidate.three) || square.two.isTheSameTree(candidate.four) {
					if square.three.isTheSameTree(candidate.one) || square.three.isTheSameTree(candidate.two) || square.three.isTheSameTree(candidate.three) || square.three.isTheSameTree(candidate.four) {
						if square.four.isTheSameTree(candidate.one) || square.four.isTheSameTree(candidate.two) || square.four.isTheSameTree(candidate.three) || square.four.isTheSameTree(candidate.four) {
							if !duplicateIndex[j] {
								duplicateIndex[j] = true
								withoutDuplicates--
							}

						}
					}
				}
			}
		}
	}

	return withoutDuplicates
}

func isValid(coord int, grid [][]rune) bool {
	return coord >= 0 && coord < len(grid)
}
