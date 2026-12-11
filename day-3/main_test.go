package main

import (
	"reflect"
	"strings"
	"testing"
)

func makeGrid(in string) []string {
	return strings.Split(strings.Trim(in, "\n"), "\n")
}

func Test_makeGrid(t *testing.T) {
	tests := []struct {
		name string
		in   string
		want []string
	}{
		{
			"one",
			"#...#\n.....\n.....\n.....\n#...#\n",
			[]string{
				"#...#",
				".....",
				".....",
				".....",
				"#...#"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := makeGrid(tt.in); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("makeGrid() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_squares(t *testing.T) {
	tests := []struct {
		name string
		grid []string
		want int
	}{
		{
			"1.1", makeGrid("#...#\n.....\n.....\n.....\n#...#"), 1,
		},
		{
			"1.2", makeGrid(".#..#\n.....\n.....\n.#..#\n.....\n"), 1,
		},
		{
			"1.3", makeGrid(".....\n.....\n.##..\n.##..\n....."), 1,
		},
		{
			"1.4", makeGrid("#.###\n.##.#\n##.##\n.#.#.\n.##.#"), 1,
		},
		{
			"2.1", makeGrid("#...#\n.....\n..#.#\n.....\n#.#.#"), 2,
		},
		{
			"2.2", makeGrid("#...#\n.....\n..#.#\n.....\n#.#.#\n"), 2,
		},
		{
			"2.3", makeGrid("#...#..\n.......\n..#...#\n.......\n#...#..\n.......\n..#...#"), 2,
		},
		{
			"2.4", makeGrid(".##..\n.##.#\n.....\n#.##.\n..##."), 2,
		},
		{
			"5", makeGrid("#.#.#\n.....\n#.#.#\n.....\n#.#.#"), 5,
		},
		{
			"30", makeGrid("#####\n#####\n#####\n#####\n#####"), 30,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := squares(tt.grid); got != tt.want {
				t.Errorf("squares() = %v, want %v", got, tt.want)
			}
		})
	}
}

func Test_newGrid(t *testing.T) {
	tests := []struct {
		name string
		g    string
		want *grid
	}{
		{
			"Simple",
			"#...#\n.....\n.....\n.....\n#...#",
			&grid{
				4,
				[][]byte{
					[]byte("#...#"),
					[]byte("....."),
					[]byte("....."),
					[]byte("....."),
					[]byte("#...#"),
				},
			},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := newGrid(tt.g); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("newGrid() = %v, want %v", got, tt.want)
			}
		})
	}
}
