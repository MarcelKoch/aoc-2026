package main

import (
	"errors"
	"fmt"
	"io"
	"os"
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

func main() {
	file := "input/in.txt"
	f, err := os.Open(file)
	check(err)
	defer func(f *os.File) {
		_ = f.Close()
	}(f)

	b, err := io.ReadAll(f)
	check(err)

	d := distance(b)
	fmt.Println(d)
}
