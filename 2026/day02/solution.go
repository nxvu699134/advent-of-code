package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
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

const NumColor = 6

func part1(lines []string) (int64, error) {
	patt := map[byte]int{'r': 0, 'o': 1, 'y': 2, 'g': 3, 'b': 4, 'v': 5}
	in := make([]int, len(lines[0]))
	for i := 0; i < len(lines[0]); i++ {
		in[i] = patt[lines[0][i]]
	}

	cur := 0
	sum := int64(0)
	for i := 0; i < len(in); i++ {
		distance := in[i] - cur
		if distance <= 0 {
			distance += NumColor
		}
		cur = in[i]
		sum += int64(distance)
	}
	return sum, nil
}

func part2(lines []string) (int64, error) {
	dict := map[byte]int{'r': 0, 'o': 0, 'y': 0, 'g': 0, 'b': 0, 'v': 0}
	for i := 0; i < len(lines[0]); i++ {
		dict[lines[0][i]]++
	}
	patt := []byte{'r', 'v', 'b', 'g', 'y', 'o'}
	sum := int64(0)
	cur := 0
	for i := 0; i < len(patt); i++ {
		c := patt[i]
		freq := dict[c]
		if freq <= 0 {
			continue
		}
		sum += int64(freq-1) * NumColor
		sum += NumColor - int64(i-cur)
		cur = i
	}
	return sum, nil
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
