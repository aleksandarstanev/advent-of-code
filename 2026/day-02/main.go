package main

import (
	"fmt"
	"log"
	"os"
)

func part1(instructions string) {
	position := 0
	mp := make(map[rune]int)

	mp['r'] = 0
	mp['o'] = 1
	mp['y'] = 2
	mp['g'] = 3
	mp['b'] = 4
	mp['v'] = 5

	for _, c := range instructions {
		if position%6 == mp[c] {
			position += 6
		} else {
			position = position + (mp[c]-position%6+6)%6
		}
	}

	fmt.Println("Part 1:", position)
}

func part2(instructions string) {
	mp := make(map[rune]int)

	mp['r'] = 0
	mp['o'] = 1
	mp['y'] = 2
	mp['g'] = 3
	mp['b'] = 4
	mp['v'] = 5

	cnt := make(map[rune]int)

	for _, c := range instructions {
		cnt[c]++
	}

	position := 0
	for i := 0; i < len(instructions); i++ {
		best, color := 0, 'r'
		for _, c := range "roygbv" {
			if cnt[c] == 0 {
				continue
			}

			var cur int
			if position%6 == mp[c] {
				cur = 6
			} else {
				cur = (mp[c] - position%6 + 6) % 6
			}

			if cur > best {
				best = cur
				color = c
			}
		}

		cnt[color]--
		position += best

	}

	fmt.Println("Part 2:", position)

}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	instructions := string(b)

	part2(instructions)
}
