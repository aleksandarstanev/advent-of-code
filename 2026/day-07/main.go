package main

import (
	"bufio"
	"fmt"
	"log"
	"math/big"
	"os"
	"strconv"
	"strings"
)

type Pair struct {
	first, second int
}

type Input map[string][]string

func parseCoordinates(instruction string) Pair {
	coordsParts := strings.Split(instruction, "is at ")[1]
	coords := strings.Split(coordsParts, ",")

	x, _ := strconv.Atoi(coords[0])
	y, _ := strconv.Atoi(coords[1])

	return Pair{
		first:  x,
		second: y,
	}
}

func parseRelativeCoordinates(instruction string) (Pair, string) {
	relativePart := strings.Split(instruction, "is ")[1]
	parts := strings.Split(relativePart, " from ")

	coords := strings.Split(parts[0], ",")

	x, _ := strconv.Atoi(coords[0])
	y, _ := strconv.Atoi(coords[1])

	return Pair{
		first:  x,
		second: y,
	}, parts[1]
}

func parseBetweenInstruction(instruction string) (string, string) {
	betweenPart := strings.Split(instruction, "is between ")[1]
	nodes := strings.Split(betweenPart, " and ")

	return nodes[0], nodes[1]
}

func findLocation(node string, input Input, memo map[string]Pair) Pair {
	if v, ok := memo[node]; ok {
		return v
	}

	instructions := input[node]
	location := Pair{
		first:  -1,
		second: -1,
	}

	for _, instruction := range instructions {
		if strings.Contains(instruction, "is at") {
			coords := parseCoordinates(instruction)
			memo[node] = coords
			location = coords
			break
		} else if strings.Contains(instruction, " is between ") {
			node1, node2 := parseBetweenInstruction(instruction)

			location1 := findLocation(node1, input, memo)
			location2 := findLocation(node2, input, memo)

			if location1.first != -1 && location1.second != -1 && location2.first != -1 && location2.second != -1 {
				coords := Pair{
					first:  (location1.first + location2.first) / 2,
					second: (location1.second + location2.second) / 2,
				}

				memo[node] = coords
				location = coords
				break
			}
		} else {
			coords, relativeNode := parseRelativeCoordinates(instruction)

			relativeLocation := findLocation(relativeNode, input, memo)

			if relativeLocation.first != -1 {
				coords := Pair{
					first:  relativeLocation.first + coords.first,
					second: relativeLocation.second + coords.second,
				}

				memo[node] = coords
				location = coords
				break
			}
		}
	}

	if location.first == -1 {
		return location
	}

	for _, instruction := range instructions {
		if strings.Contains(instruction, " is between ") {
			node1, node2 := parseBetweenInstruction(instruction)

			location1 := findLocation(node1, input, memo)
			location2 := findLocation(node2, input, memo)

			if location1.first != -1 && location1.second != -1 {
				coords := Pair{
					first:  (location.first + (location.first - location1.first)),
					second: (location.second + (location.second - location1.second)),
				}

				memo[node2] = coords
			} else if location2.first != -1 && location2.second != -1 {
				coords := Pair{
					first:  (location.first + (location.first - location2.first)),
					second: (location.second + (location.second - location2.second)),
				}

				memo[node1] = coords
			}
		} else if strings.Contains(instruction, " is ") && !strings.Contains(instruction, "is at") {
			coords, relativeNode := parseRelativeCoordinates(instruction)

			relativeLocation := findLocation(relativeNode, input, memo)

			if relativeLocation.first == -1 {
				coords := Pair{
					first:  location.first - coords.first,
					second: location.second - coords.second,
				}

				memo[relativeNode] = coords
			}
		}
	}

	return location
}

func part1(input Input) {
	memo := make(map[string]Pair)

	coordinates := findLocation("SHOVEL", input, memo)
	fmt.Println("Part 1:", coordinates.first, coordinates.second)

}

// Equation is a linear equation over one axis: the sum of coefficient * node,
// plus the value stored under constant, equals zero.
type Equation map[string]*big.Rat

// constant is the key of an Equation's constant term. No node has an empty name.
const constant = ""

func (e Equation) add(key string, value *big.Rat) {
	sum := new(big.Rat).Set(value)
	if current, ok := e[key]; ok {
		sum.Add(sum, current)
	}

	if sum.Sign() == 0 {
		delete(e, key)
	} else {
		e[key] = sum
	}
}

// eliminate removes node from e, using an equation where node has coefficient 1.
func (e Equation) eliminate(node string, solved Equation) {
	coefficient, ok := e[node]
	if !ok {
		return
	}

	factor := new(big.Rat).Neg(coefficient)
	for key, value := range solved {
		e.add(key, new(big.Rat).Mul(factor, value))
	}
}

// buildEquations turns every instruction into an equation for the axis picked by axis.
func buildEquations(input Input, axis func(Pair) int) []Equation {
	var equations []Equation

	for node, instructions := range input {
		for _, instruction := range instructions {
			equation := Equation{}

			if strings.Contains(instruction, " is at ") {
				// node - value = 0
				coords := parseCoordinates(instruction)
				equation.add(node, big.NewRat(1, 1))
				equation.add(constant, big.NewRat(int64(-axis(coords)), 1))
			} else if strings.Contains(instruction, " is between ") {
				// 2*node - node1 - node2 = 0
				node1, node2 := parseBetweenInstruction(instruction)
				equation.add(node, big.NewRat(2, 1))
				equation.add(node1, big.NewRat(-1, 1))
				equation.add(node2, big.NewRat(-1, 1))
			} else {
				// node - relativeNode - offset = 0
				coords, relativeNode := parseRelativeCoordinates(instruction)
				equation.add(node, big.NewRat(1, 1))
				equation.add(relativeNode, big.NewRat(-1, 1))
				equation.add(constant, big.NewRat(int64(-axis(coords)), 1))
			}

			equations = append(equations, equation)
		}
	}

	return equations
}

// solve finds the value of target by Gauss-Jordan elimination. It returns false
// if the equations don't pin target down to a single value.
func solve(equations []Equation, target string) (*big.Rat, bool) {
	// solved[node] has coefficient 1 for node and mentions no other solved node.
	solved := make(map[string]Equation)

	for _, equation := range equations {
		var known []string
		for key := range equation {
			if _, ok := solved[key]; ok {
				known = append(known, key)
			}
		}
		for _, node := range known {
			equation.eliminate(node, solved[node])
		}

		pivot := constant
		for key := range equation {
			if key != constant {
				pivot = key
				break
			}
		}
		if pivot == constant {
			continue // the equation adds nothing new
		}

		inverse := new(big.Rat).Inv(equation[pivot])
		for key, value := range equation {
			equation[key] = new(big.Rat).Mul(value, inverse)
		}

		for _, other := range solved {
			other.eliminate(pivot, equation)
		}
		solved[pivot] = equation
	}

	equation, ok := solved[target]
	if !ok {
		return nil, false
	}
	for key := range equation {
		if key != target && key != constant {
			return nil, false
		}
	}

	value := new(big.Rat)
	if c, ok := equation[constant]; ok {
		value.Neg(c)
	}
	return value, true
}

func part2(input Input) {
	x, okX := solve(buildEquations(input, func(p Pair) int { return p.first }), "X")
	y, okY := solve(buildEquations(input, func(p Pair) int { return p.second }), "X")

	if !okX || !okY {
		fmt.Println("Part 2: X can't be determined")
		return
	}

	fmt.Println("Part 2:", x.RatString(), y.RatString())
}

func main() {
	file, err := os.Open("input.txt")
	if err != nil {
		log.Fatal(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	var input Input
	input = make(map[string][]string)
	for scanner.Scan() {
		line := scanner.Text()

		node := strings.Split(line, " is")[0]

		input[node] = append(input[node], line)
	}

	// part1(input)
	part2(input)
}
