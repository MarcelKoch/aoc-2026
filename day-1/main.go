package main

import (
	"flag"
	"fmt"
	"io"
	"os"
	"slices"
	"strconv"
	"strings"
)

func check(e error) {
	if e != nil {
		panic(e)
	}
}

func Map[T, V any](ts []T, fn func(T) V) []V {
	result := make([]V, len(ts))
	for i, t := range ts {
		result[i] = fn(t)
	}
	return result
}

type countedVal struct {
	val int
	cnt int
}

func CompareVal(c, other countedVal) int {
	diff := c.val - other.val
	switch {
	case diff < 0:
		return -1
	case diff > 0:
		return 1
	default:
		return 0
	}
}

func CompareCnt(c, other countedVal) int {
	diff := c.cnt - other.cnt
	switch {
	case diff < 0:
		return -1
	case diff > 0:
		return 1
	default:
		return 0
	}
}

func toCountedVal(id int) countedVal {
	return countedVal{val: id, cnt: 1}
}

func readInput(file string) []countedVal {
	f, err := os.Open(file)
	check(err)
	defer f.Close()

	b, err := io.ReadAll(f)
	check(err)

	s := strings.Trim(string(b), " \n")
	ss := strings.Split(s, "\n")

	return Map(ss, func(s_ string) countedVal {
		v, err := strconv.Atoi(s_)
		check(err)
		return toCountedVal(v)
	})
}

func main() {
	file := flag.String("f", "day-1/input/in.txt", "file to read")
	opt := flag.String("opt", "max", "[max | min]")
	flag.Parse()

	var ids = readInput(*file)

	slices.SortFunc(ids, CompareVal)
	for i, c := range ids {
		var inc = 0
		if i > 0 && c.val == ids[i-1].val {
			inc = ids[i-1].cnt
		}
		ids[i].cnt += inc
	}
	slices.Reverse(ids)
	ids = slices.CompactFunc(ids, func(a countedVal, b countedVal) bool {
		return a.val == b.val
	})
	slices.SortFunc(ids, CompareCnt)

	if *opt == "max" {
		slices.Reverse(ids)
	}

	fmt.Println(ids[0].val * ids[1].val * ids[2].val)
}
