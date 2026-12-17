package main

import (
	"fmt"
	"os"
	"sort"
	"strconv"
	"strings"
)

type frequency struct {
	number int
	count  int
}

func main() {
	input, err := parse(string(readInput()))
	if err != nil {
		fmt.Fprintf(os.Stderr, "parse puzzle input: %v\n", err)
		os.Exit(1)
	}

	// count the numbers
	counts := make(map[int]int)
	for _, number := range input {
		counts[number]++
	}

	frequencies := make([]frequency, 0, len(counts))
	for number, count := range counts {
		frequencies = append(frequencies, frequency{number: number, count: count})
	}

	sort.Slice(frequencies, func(i, j int) bool {
		a, b := frequencies[i], frequencies[j]
		if a.count == b.count {
			return a.number < b.number
		}
		return a.count > b.count
	})

	if len(frequencies) < 3 {
		fmt.Print("need at least three distinct numbers")
		os.Exit(1)
	}

	fmt.Printf("Part 1: %s\n", part1(frequencies))
	fmt.Printf("Part 2: %s\n", part2(frequencies))
}

// Find the three most common numbers and multiply them
func part1(frequencies []frequency) string {

	top := frequencies[:3]

	result := top[0].number * top[1].number * top[2].number
	return strconv.Itoa(result)
}

// Find the three least common numbers and multiply them
func part2(frequencies []frequency) string {

	last := frequencies[len(frequencies)-3:]
	result := last[0].number * last[1].number * last[2].number

	return strconv.Itoa(result)
}

func parse(input string) ([]int, error) {
	lines := strings.Split(input, "\n")
	numbers := make([]int, 0, len(lines))
	for i, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		number, err := strconv.Atoi(line)
		if err != nil {
			return nil, fmt.Errorf("line %d: %w", i+1, err)
		}
		numbers = append(numbers, number)
	}
	return numbers, nil
}

func readInput() []byte {
	path := "../../inputs/2026/day01.txt"
	if len(os.Args) > 1 {
		path = os.Args[1]
	}
	input, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "read puzzle input: %v\n", err)
		os.Exit(1)
	}
	return input
}
