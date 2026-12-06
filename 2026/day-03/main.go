package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

func part1(grid []string) {
	rows, cols := len(grid), len(grid[0])
	ans := 0
	for r := 0; r < rows-1; r++ {
		for c := 0; c < cols-1; c++ {
			if grid[r][c] != '#' {
				continue
			}

			for i := 1; r+i < rows && c+i < cols; i++ {
				if grid[r+i][c] == '#' && grid[r][c+i] == '#' && grid[r+i][c+i] == '#' {
					ans++
				}
			}
		}
	}

	fmt.Println("Part 1:", ans)
}

func part2(grid []string) {
	rows, cols := len(grid), len(grid[0])
	ans := 0
	for r := 0; r < rows; r++ {
		for c := 0; c < cols; c++ {
			for r2 := 0; r2 < rows; r2++ {
				for c2 := 0; c2 < cols; c2++ {
					if r == r2 && c == c2 {
						continue
					}

					if grid[r][c] != '#' || grid[r2][c2] != '#' {
						continue
					}

					deltaR := r - r2
					deltaC := c - c2

					r3 := r + deltaC
					c3 := c - deltaR

					if r3 < 0 || r3 >= rows || c3 < 0 || c3 >= cols || grid[r3][c3] != '#' {
						continue
					}

					r4 := r2 + deltaC
					c4 := c2 - deltaR

					if r4 < 0 || r4 >= rows || c4 < 0 || c4 >= cols || grid[r4][c4] != '#' {
						continue
					}

					ans++

				}
			}
		}
	}

	fmt.Println("Part 2:", ans/4)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var grid []string
	for scanner.Scan() {
		line := scanner.Text()

		grid = append(grid, line)
	}

	part2(grid)
}
