package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

func TestDay01Samples(t *testing.T) {
	samples := []struct {
		file  string
		part1 string
		part2 string
	}{
		// Add input files under testdata and list their expected answers here.
		{file: "sample.txt", part1: "186276", part2: "193050"},
	}
	for _, sample := range samples {
		t.Run(sample.file, func(t *testing.T) {
			checkDay01Answers(t, filepath.Join("testdata", sample.file), sample.part1, sample.part2)
		})
	}
}

func TestDay01RealInput(t *testing.T) {
	input := filepath.Join("..", "..", "inputs", "2026", "day01.txt")
	if _, err := os.Stat(input); os.IsNotExist(err) {
		t.Skip("local puzzle input is missing")
	} else if err != nil {
		t.Fatal(err)
	}
	checkDay01Answers(t, input, "112105312", "142554384")
}

func checkDay01Answers(t *testing.T, input, part1, part2 string) {
	t.Helper()
	output, err := exec.Command("go", "run", ".", input).CombinedOutput()
	if err != nil {
		t.Fatalf("run Day 1: %v\n%s", err, output)
	}
	want := fmt.Sprintf("Part 1: %s\nPart 2: %s\n", part1, part2)
	if got := string(output); got != want {
		t.Errorf("output = %q, want %q", got, want)
	}
}
