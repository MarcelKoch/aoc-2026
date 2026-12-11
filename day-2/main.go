package main

import (
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"
)

const PATTERN = "roygbv"

var ErrPos = errors.New("invalid position")

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func nextWaypoint(pos int, w byte) (int, error) {
	if pos < 0 || pos >= len(PATTERN) {
		return 0, ErrPos
	}

	offset := strings.IndexByte(PATTERN, w)

	if offset <= pos {
		return len(PATTERN) - pos + offset, nil
	}

	return offset - pos, nil
}

func distance(instructions []byte) int {
	var dist = 0
	for _, instruction := range instructions {
		pos := dist % len(PATTERN)
		offset, err := nextWaypoint(pos, instruction)
		check(err)
		dist += offset
	}
	return dist
}

func distanceReordered(instructions []byte) (int, []byte) {
	slices.SortFunc(instructions, func(a, b byte) int {
		wA, _ := nextWaypoint(0, a)
		wB, _ := nextWaypoint(0, b)
		if wA < wB {
			return -1
		}
		return 1
	})
	slices.Reverse(instructions)
	return distance(instructions), instructions
}

func main() {
	file := "day-2/input/in.txt"
	f, err := os.Open(file)
	check(err)
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	b, err := io.ReadAll(f)
	check(err)

	d, _ := distanceReordered(b)
	fmt.Println(d)
}
