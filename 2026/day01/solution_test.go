package main

import (
	"fmt"
	"strings"
	"testing"
)

const exampleInput = `57
57
55
57
76
78
57
45
43
78
43
76
43
78
57
45
57
76
43
43
76`

func TestPart1(t *testing.T) {
	checkExamples(t, part1, []testExample{
		{input: exampleInput, want: 186276},
	})
}

func TestPart2(t *testing.T) {
	checkExamples(t, part2, []testExample{
		{input: exampleInput, want: 12},
	})
}

type testExample struct {
	input string
	want  int64
}

func checkExamples(t *testing.T, solve func([]string) (int64, error), examples []testExample) {
	t.Helper()
	if len(examples) == 0 {
		t.Skip("no examples yet")
	}
	for i, example := range examples {
		t.Run(fmt.Sprintf("example_%d", i+1), func(t *testing.T) {
			lines, err := readLines(strings.NewReader(example.input))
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
