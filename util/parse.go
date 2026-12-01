package util

import (
	"bufio"
	"os"
	fp "path/filepath"
	"strconv"
	"strings"
)

const InputFileEasy = "easy.txt"
const InputFileFull = "full.txt"

func ReadStringList(filepath string) ([]string, error) {
	p, err := fp.Abs(filepath)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var lines []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}

	return lines, scanner.Err()
}

func ReadMatrix(filepath string) ([][]int, error) {
	p, err := fp.Abs(filepath)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var matrix [][]int
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row := []int{}
		for _, n := range strings.Split(scanner.Text(), "") {
			num, err := strconv.Atoi(n)
			if err != nil {
				return [][]int{}, err
			}
			row = append(row, num)
		}
		matrix = append(matrix, row)
	}

	return matrix, scanner.Err()
}

func ReadMatrixString(filepath string) ([][]string, error) {
	p, err := fp.Abs(filepath)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var matrix [][]string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		row := []string{}
		for _, n := range strings.Split(scanner.Text(), "") {
			row = append(row, n)
		}
		matrix = append(matrix, row)
	}

	return matrix, scanner.Err()
}

func ReadRuneGrid(filepath string) ([][]rune, error) {
	p, err := fp.Abs(filepath)
	if err != nil {
		return nil, err
	}
	file, err := os.Open(p)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	var grid [][]rune
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		grid = append(grid, []rune(scanner.Text()))
	}

	return grid, scanner.Err()
}
