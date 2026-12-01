package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"sort"
	"strconv"
)

func readLines(r io.Reader) ([]string, error) {
	scanner := bufio.NewScanner(r)
	scanner.Buffer(make([]byte, 4096), 1024*1024)
	var lines []string
	for scanner.Scan() {
		lines = append(lines, scanner.Text())
	}
	return lines, scanner.Err()
}

func part1(lines []string) (int64, error) {
	dict := make(map[int]int)
	for i := 0; i < len(lines); i++ {
		num, _ := strconv.Atoi(lines[i])
		if _, ok := dict[num]; !ok {
			dict[num] = 0
		}
		dict[num]++
	}
	keys := make([]int, 0, len(dict))
	for k := range dict {
		keys = append(keys, k)
	}
	sort.SliceStable(keys, func(i, j int) bool { return dict[keys[i]] > dict[keys[j]] })
	return int64(keys[0]) * int64(keys[1]) * int64(keys[2]), nil
}

func part2(lines []string) (int64, error) {
	dict := make(map[int]int)
	for i := 0; i < len(lines); i++ {
		num, _ := strconv.Atoi(lines[i])
		if _, ok := dict[num]; !ok {
			dict[num] = 0
		}
		dict[num]++
	}
	keys := make([]int, 0, len(dict))
	for k := range dict {
		keys = append(keys, k)
	}
	sort.SliceStable(keys, func(i, j int) bool { return dict[keys[i]] < dict[keys[j]] })
	return int64(keys[0]) * int64(keys[1]) * int64(keys[2]), nil
}

func run() error {
	inputPath := flag.String("input", "input.txt", "path to puzzle input")
	flag.Parse()

	file, err := os.Open(*inputPath)
	if err != nil {
		return err
	}
	defer file.Close()

	lines, err := readLines(file)
	if err != nil {
		return err
	}
	for i, solve := range []func([]string) (int64, error){part1, part2} {
		answer, err := solve(lines)
		if err != nil {
			return fmt.Errorf("part %d: %w", i+1, err)
		}
		fmt.Printf("Part %d: %d\n", i+1, answer)
	}
	return nil
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
