package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"sort"
	"strconv"
)

type Pair struct {
	first  int
	second int
}

func solvePart(nums []int, part int) {
	countMap := make(map[int]int)

	for _, num := range nums {
		countMap[num]++
	}

	countOccurrences := make([]Pair, 0)
	for k, v := range countMap {
		countOccurrences = append(countOccurrences, Pair{
			first:  k,
			second: v,
		})
	}

	sort.Slice(countOccurrences, func(i, j int) bool {
		if part == 1 {
			return countOccurrences[i].second > countOccurrences[j].second
		} else {
			return countOccurrences[i].second < countOccurrences[j].second
		}
	})

	fmt.Println("Part 1: ", countOccurrences[0].first*countOccurrences[1].first*countOccurrences[2].first)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	nums := make([]int, 0)
	for scanner.Scan() {
		line := scanner.Text()

		num, _ := strconv.Atoi(line)
		nums = append(nums, num)
	}

	solvePart(nums, 2)
}
