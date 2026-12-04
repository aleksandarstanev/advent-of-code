package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
)

type Input struct {
	barcodes []string
}

func solve(barcode string) int {
	instructions := 1
	for ; instructions <= len(barcode); instructions++ {
		works := true
		for i := 0; i <= len(barcode)-instructions; i++ {
			target := barcode[i]
			for j := i; j < len(barcode); j += instructions {
				if barcode[j] != target && barcode[j] != '?' {
					if target == '?' {
						target = barcode[j]
					} else {
						works = false
					}
				}
			}
		}

		if works {
			break
		}
	}

	return instructions
}

func part1(input Input) {
	ans := 0
	for _, barcode := range input.barcodes {
		ans += solve(barcode)
	}

	fmt.Println("Part 1: ", ans)
}

func part2(input Input) {
	barcode := ""
	for _, section := range input.barcodes {
		barcode += section
	}

	ans := solve(barcode)
	fmt.Println("Part 2", ans)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var input Input
	for scanner.Scan() {
		line := scanner.Text()

		input.barcodes = append(input.barcodes, line)
	}

	part2(input)
}
