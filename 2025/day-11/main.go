package main

import (
	"bufio"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

type Device struct {
	name    string
	outputs []string
}

type Input struct {
	devices []Device
}

func dfs(current string, target string, path string, nameToDevice map[string]*Device, memo map[string]int) int {
	if current == target {
		return 1
	}

	if val, found := memo[path]; found {
		return val
	}

	device, ok := nameToDevice[current]
	if !ok {
		return 0
	}

	ans := 0
	for _, next := range device.outputs {
		ans += dfs(next, target, path+next, nameToDevice, memo)
	}

	memo[path] = ans
	return ans
}

func topologicalSort(current string, nameToDevice map[string]*Device, visited map[string]bool) []string {
	visited[current] = true

	device, ok := nameToDevice[current]
	if !ok {
		return make([]string, 0)
	}

	ordered := make([]string, 0)
	for _, next := range device.outputs {
		if _, ok := visited[next]; !ok {
			sorted := topologicalSort(next, nameToDevice, visited)
			for _, node := range sorted {
				ordered = append(ordered, node)
			}
		}
	}

	ordered = append(ordered, current)
	return ordered
}

func part1(nameToDevice map[string]*Device) {
	memo := make(map[string]int)
	ans := dfs("you", "out", "you", nameToDevice, memo)

	fmt.Println("Part 1:", ans)
}

func part2(nameToDevice map[string]*Device) {
	visited := make(map[string]bool)
	ordered := topologicalSort("svr", nameToDevice, visited)

	slices.Reverse(ordered)

	pathsNoDacFft := make(map[string]int)
	pathsDac := make(map[string]int)
	pathsFft := make(map[string]int)
	pathsDacFft := make(map[string]int)

	pathsNoDacFft["svr"] = 1

	for _, current := range ordered {
		device, ok := nameToDevice[current]
		if !ok {
			continue
		}

		for _, next := range device.outputs {
			if next != "dac" && next != "fft" {
				pathsNoDacFft[next] += pathsNoDacFft[current]
				pathsDac[next] += pathsDac[current]
				pathsFft[next] += pathsFft[current]
				pathsDacFft[next] += pathsDacFft[current]
			} else if next == "dac" {
				pathsDac[next] = pathsDac[next] + pathsNoDacFft[current]
				pathsDacFft[next] = pathsDacFft[next] + pathsFft[current]
			} else {
				pathsFft[next] = pathsFft[next] + pathsNoDacFft[current]
				pathsDacFft[next] = pathsDacFft[next] + pathsDac[current]
			}
		}
	}

	ans := pathsDacFft["out"]
	fmt.Println("Part 2:", ans)
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var input Input
	nameToDevice := make(map[string]*Device)
	for scanner.Scan() {
		line := scanner.Text()
		parts := strings.Split(line, ": ")
		name := parts[0]
		outputs := strings.Split(parts[1], " ")

		device := Device{
			name:    name,
			outputs: outputs,
		}

		nameToDevice[name] = &device

		input.devices = append(input.devices, device)
	}

	// part1(nameToDevice)
	part2(nameToDevice)
}
