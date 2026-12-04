package day4

import (
	"advent-of-code-go/util"
	"fmt"
	"strings"
)

const day = "2026/day4"

var inputFile string

const colors = "roygbv"

func Solve(easy bool) (name string, res int, err error) {
	name = day
	setInput(easy)
	barcodes, err := util.ReadStringList(inputFile)
	if err != nil {
		return
	}

	sum := partOne(barcodes)

	res, err = sum, nil

	return
}

func setInput(easy bool) {
	if easy {
		inputFile = day + "/" + util.InputFileEasy
	} else {
		inputFile = day + "/" + util.InputFileFull
	}
}

func partOne(barcodes []string) int {
	sum := 0

	for _, bc := range barcodes {

		knownColors := map[rune][]int{}
		for i, r := range bc {
			knownColors[r] = append(knownColors[r], i)
		}

		if len(knownColors) == 1 {
			fmt.Println("all ?")
			sum++
			continue
		}

		toFillIn := knownColors['?']
		if len(toFillIn) == 0 {
			res := findMinStr(bc)
			sum += len(res)
		} else if len(knownColors) == 2 && len(toFillIn) > 0 {
			sum++
		} else if len(toFillIn) == 1 {
			countOthers := 0
			for k, _ := range knownColors {
				if k == '?' {
					continue
				}
				countOthers++
			}
			fmt.Println(countOthers)
			sum += countOthers
		} else {
			res := findMinStrWithSubstitutes(bc, knownColors)
			sum += len(res)
		}
	}

	return sum
}

func findMinStr(barcode string) string {
	combos := findCombos(barcode)

	fmt.Println(combos)
	s, done := findMin(barcode, combos)
	if done {
		return s
	}
	return ""
}

func findMin(barcode string, combos map[string]int) (string, bool) {
	l := len(barcode)

	for k, v := range combos {
		if k == barcode {
			continue
		}
		remainder := l % v
		attempt := strings.Repeat(k, v)
		if remainder >= len(k) {
			for i := 0; i <= remainder; i++ {
				attempt += k
			}
		} else {
			attempt += k[:remainder]
		}
		fmt.Println(attempt)
		if attempt == barcode {
			fmt.Println("result = ", k)
			return k, true
		}
	}
	return "", false
}

func findCombos(barcode string) map[string]int {
	combos := map[string]int{}
	for i, _ := range barcode {
		combos[barcode[:i+1]] = 0
	}

	for k, _ := range combos {
		combos[k] = strings.Count(barcode, k)
	}
	return combos
}

func findMinStrWithSubstitutes(barcode string, knownColors map[rune][]int) string {
	combos := findCombos(barcode)

	fmt.Println(combos)

	newCombos := map[string]int{}
	for k, v := range combos {
		if strings.Count(k, "?") == 0 {
			newCombos[k] = v
		}

		for color, _ := range knownColors {
			if color == '?' {
				continue
			}
			attempt := strings.ReplaceAll(k, "?", string(color))
			newBarcode := strings.ReplaceAll(barcode, "?", string(color))
			c := strings.Count(newBarcode, attempt)
			if c != 0 {
				newCombos[attempt] = c
			}
		}
	}

	s, done := findMin(barcode, newCombos)
	if done {
		return s
	}
	return ""
}

func findMinStrWithSubstitutes2(barcode string, knownColors map[rune][]int) string {
	toReplace := barcode
	for _, hole := range knownColors['?'] {
		for k, v := range knownColors {
			if k == '?' {
				continue
			}
			s := strings.Replace(toReplace, "?", string(k), 1)
		}
	}
}
