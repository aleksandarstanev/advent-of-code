package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"
)

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	ans := 0
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ": ")

		sizesStr := strings.Split(parts[0], "x")
		quantitiesStr := strings.Split(parts[1], " ")

		width, _ := strconv.Atoi(sizesStr[0])
		height, _ := strconv.Atoi(sizesStr[1])

		totalQuantities := 0
		for _, q := range quantitiesStr {
			quantity, _ := strconv.Atoi(q)
			totalQuantities += quantity
		}

		if width*height >= totalQuantities*9 {
			ans += 1
		}
	}

	fmt.Println("Part 1: ", ans)
}
