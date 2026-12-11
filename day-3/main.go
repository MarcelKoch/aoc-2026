package main

import "strings"

type pos struct {
	x, y int
}

type grid struct {
	size int
	vals [][]byte
}

func newGrid(g string) *grid {
	lines := strings.Split(strings.Trim(g, "\n"), "\n")

	if len(lines) == 0 {
		return nil
	}

	size := len(lines)
	for _, line := range lines {
		if len(line) != size {
			return nil
		}
	}

	res := grid{size, make([][]byte, size)}
	for idx, line := range lines {
		res.vals[idx] = []byte(line)
	}

	return &res
}

func hasSquare(g *grid, p pos, size int) bool {
	distX := g.size - p.x
	distY := g.size - p.y
	if size > distX || size > distY {
		return false
	}

	return false
}

func squares(grid []string) int {
	return 0
}

func main() {
}
