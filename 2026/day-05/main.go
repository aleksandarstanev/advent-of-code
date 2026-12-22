package main

import (
	"fmt"
	"log"
	"os"
	"strings"
)

type Operation int

const (
	Append Operation = iota
	Multiply
	Divide
	ReplaceDigits
	Octal
	Backspace
)

type Transformer func(value int) int

func appendDigitTransformer(digit int) Transformer {
	return func(value int) int {
		return value*10 + digit
	}
}

func multiplyTransformer(digit int) Transformer {
	return func(value int) int {
		return value * digit
	}
}

func divideTransformer(digit int) Transformer {
	return func(value int) int {
		return value / digit
	}
}

func replaceDigitsTransfomer(from, to int) Transformer {
	return func(value int) int {
		digits := make([]int, 0)
		if value == 0 && from == 0 {
			return to
		}

		for value > 0 {
			digit := value % 10
			if digit == from {
				digit = to
			}

			digits = append(digits, digit)
			value /= 10
		}

		result := 0
		for i := len(digits) - 1; i >= 0; i-- {
			result = result*10 + digits[i]
		}

		return result
	}
}

func octalTransformer(value int) int {
	digits := make([]int, 0)
	for value > 0 {
		remainder := value % 8
		value /= 8
		digits = append(digits, remainder)
	}

	result := 0
	for i := len(digits) - 1; i >= 0; i-- {
		result = result*10 + digits[i]
	}

	return result
}

func removeLastDigitTransformer(value int) int {
	return value / 10
}

type Input struct {
	transformers []Transformer
}

func part1(input Input) {
	possibleNumbers := make(map[int]bool)

	transformers := input.transformers
	for i := -1; i < len(transformers); i++ {
		for j := -1; j < len(transformers); j++ {
			for k := -1; k < len(transformers); k++ {
				value := 0
				if i >= 0 {
					value = transformers[i](value)
				}
				if j >= 0 {
					value = transformers[j](value)
				}
				if k >= 0 {
					value = transformers[k](value)
				}

				possibleNumbers[value] = true
			}
		}
	}

	ans := 0
	for k := range possibleNumbers {
		ans += k
	}

	fmt.Println("Part 1:", ans)
}

func bruteForce(value int, transformers []Transformer, seen map[int]bool) {
	if seen[value] {
		return
	}

	if value >= 10000 {
		return
	}

	seen[value] = true

	for _, transformer := range transformers {
		bruteForce(transformer(value), transformers, seen)
	}
}

func part2(input Input) {
	seen := make(map[int]bool)

	bruteForce(0, input.transformers, seen)

	ans := 0
	for k := range seen {
		ans += k
	}

	fmt.Println("Part 2:", ans)
}

func main() {
	b, err := os.ReadFile("input.txt")
	if err != nil {
		log.Fatal(err)
	}

	var input Input
	instructions := strings.Split(string(b), " ")
	for _, instruction := range instructions {
		raw := instruction[1 : len(instruction)-1]

		if raw == "oct" {
			input.transformers = append(input.transformers, octalTransformer)
		} else if raw == "bksp" {
			input.transformers = append(input.transformers, removeLastDigitTransformer)
		} else if len(raw) == 1 {
			input.transformers = append(input.transformers, appendDigitTransformer(int(raw[0]-'0')))
		} else if raw[0] == '*' {
			input.transformers = append(input.transformers, multiplyTransformer(int(raw[1]-'0')))
		} else if raw[0] == '/' {
			input.transformers = append(input.transformers, divideTransformer(int(raw[1]-'0')))
		} else if raw[1] == '-' {
			input.transformers = append(input.transformers, replaceDigitsTransfomer(int(raw[0]-'0'), int(raw[3]-'0')))
		}
	}

	// part1(input)
	part2(input)
}
