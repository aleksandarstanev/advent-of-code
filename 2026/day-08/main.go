package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
)

type Input struct {
	seed          string
	start, length int
}

func getExtendedSeed(input Input) string {
	current := input.seed

	n := 1
	for len(current) < input.start+input.length {
		tmp := current

		for i := 0; i < n; i++ {
			tmp += string(current[2*n-2-i])
		}

		current = tmp

		n++
	}

	return current
}

func part1(input Input) {
	ans := getExtendedSeed(input)

	fmt.Println("Part 1:", ans[input.start-1:input.start+input.length-1])
}

func part2(input Input) {
	actualStart := int64(input.start) + int64(100000000000000)

	i := int64(1)
	cur := int64(len(input.seed))
	for cur < actualStart {
		cur += i
		i++
	}

	newStart := i + cur - actualStart + int64(input.length)

	i = int64(1)
	cur2 := int64(len(input.seed))
	for cur2 < newStart {
		cur2 += i

		i++
	}

	newStart2 := i + cur2 - newStart + int64(input.length)

	newStartInt := int(newStart2)
	ans := getExtendedSeed(Input{
		seed:   input.seed,
		start:  newStartInt,
		length: input.length,
	})

	fmt.Println("Part 2:", ans[newStartInt-1:newStartInt+input.length-1])
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	scanner.Scan()
	seed := scanner.Text()

	scanner.Scan()
	start, _ := strconv.Atoi(scanner.Text())

	scanner.Scan()
	length, _ := strconv.Atoi(scanner.Text())

	input := Input{
		seed:   seed,
		start:  start,
		length: length,
	}

	// part1(input)
	part2(input)
}
