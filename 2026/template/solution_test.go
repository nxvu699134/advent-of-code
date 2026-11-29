package main

import (
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"
)

func TestReadLines(t *testing.T) {
	got, err := readLines(strings.NewReader("first\r\n\nthird\n"))
	if err != nil {
		t.Fatal(err)
	}
	want := []string{"first", "", "third"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("readLines() = %v, want %v", got, want)
	}
}

func TestExample(t *testing.T) {
	tests := []struct {
		name  string
		solve func([]string) (int64, error)
		want  string // Set to the expected answer, e.g. "76". Empty skips the test.
	}{
		{"part 1", part1, ""},
		{"part 2", part2, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if tt.want == "" {
				t.Skip("set the expected answer")
			}
			file, err := os.Open("input_example.txt")
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			lines, err := readLines(file)
			if err != nil {
				t.Fatal(err)
			}
			got, err := tt.solve(lines)
			if err != nil {
				t.Fatal(err)
			}
			if fmt.Sprint(got) != tt.want {
				t.Errorf("got %d, want %s", got, tt.want)
			}
		})
	}
}
