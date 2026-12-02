package main

import (
	"fmt"
	"strings"
	"testing"
)

func TestPart1(t *testing.T) {
	checkCases(t, part1, []testCase{
		{in: `roygbv`, want: 11},
		{in: `vbgyor`, want: 30},
		{in: `vvvvvv`, want: 35},
	})
}

func TestPart2(t *testing.T) {
	checkCases(t, part2, []testCase{
		{in: `vrvbvg`, want: 33},
		{in: `groovyyoyo`, want: 55},
		{in: `roygbvroygbvroygbv`, want: 103},
	})
}

type testCase struct {
	in   string
	want int64
}

func checkCases(t *testing.T, solve func([]string) (int64, error), examples []testCase) {
	t.Helper()
	if len(examples) == 0 {
		t.Skip("no examples yet")
	}
	for i, example := range examples {
		t.Run(fmt.Sprintf("example_%d", i+1), func(t *testing.T) {
			lines, err := readLines(strings.NewReader(example.in))
			if err != nil {
				t.Fatal(err)
			}
			got, err := solve(lines)
			if err != nil {
				t.Fatal(err)
			}
			if got != example.want {
				t.Errorf("got %d, want %d", got, example.want)
			}
		})
	}
}
