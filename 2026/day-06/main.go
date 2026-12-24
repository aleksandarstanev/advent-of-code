package main

import (
	"bufio"
	"fmt"
	"log"
	"math"
	"os"
	"strconv"
	"strings"
)

type Graph map[int][]int

type Pair struct {
	first, second int
}

func bfs(node int, graph Graph, target int) int {
	queue := make([]Pair, 0)
	queue = append(queue, Pair{
		first:  node,
		second: 0,
	})

	seen := make(map[int]bool)
	levels := 0

	i := 0
	for i < len(queue) {
		current := queue[i]
		if current.second > levels {
			levels = current.second
		}

		if current.first == target {
			return current.second
		}

		for _, next := range graph[current.first] {
			_, visited := seen[next]
			if !visited {
				seen[next] = true
				queue = append(queue, Pair{
					first:  next,
					second: current.second + 1,
				})
			}
		}

		i++
	}

	return levels
}

func part1(graph Graph) {
	ans, minLevels := 0, math.MaxInt32
	for k := range graph {
		levels := bfs(k, graph, -1)

		if levels < minLevels {
			minLevels = levels
			ans = k
		}
	}

	fmt.Println("Part 1: ", ans)
}

func absInt(x int) int {
	if x < 0 {
		return -x
	}

	return x
}

// locate returns every point at the right distance from all anchors.
func locate(node int, graph Graph, anchors map[int]Pair) []Pair {
	distances := make(map[int]int)
	for id := range anchors {
		distances[id] = bfs(node, graph, id)
	}

	options := make([]Pair, 0)
	for x := 1; x <= 100; x++ {
		for y := 1; y <= 100; y++ {
			valid := true
			for id, pos := range anchors {
				if absInt(x-pos.first)+absInt(y-pos.second) != distances[id] {
					valid = false
					break
				}
			}

			if valid {
				options = append(options, Pair{x, y})
			}
		}
	}

	return options
}

func part2(graph Graph) {
	anchors := map[int]Pair{1: {47, 30}, 2: {29, 59}, 3: {56, 35}}

	for node := range graph {
		if options := locate(2026, graph, anchors); len(options) == 1 {
			fmt.Println("Part 2: ", options[0])
			return
		}

		if options := locate(node, graph, anchors); len(options) == 1 {
			anchors[node] = options[0]
		}
	}
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	graph := make(map[int][]int)
	for scanner.Scan() {
		line := scanner.Text()

		parts := strings.Split(line, "-")
		node, _ := strconv.Atoi(parts[0])

		neighbours := strings.Split(parts[1], ",")
		for _, str := range neighbours {
			neighbour, _ := strconv.Atoi(str)

			graph[node] = append(graph[node], neighbour)
			graph[neighbour] = append(graph[neighbour], node)
		}
	}

	// part1(graph)
	part2(graph)
}
