package main

import (
	"bufio"
	"fmt"
	"os"
)

type Point struct {
	x, y int
}

func main() {
	input := readInput()
	fmt.Printf("%d\n", findSquares(input))
}

func findSquares(grid []string) int {
	points := make([]Point, 0)
	set := make(map[Point]bool)

	for y, row := range grid {
		for x, ch := range row {
			if ch == '#' {
				p := Point{x, y}
				points = append(points, p)
				set[p] = true
			}
		}
	}

	squares := 0
	// find every pair of points
	for i := 0; i < len(points); i++ {
		for j := i + 1; j < len(points); j++ {
			a := points[i]
			b := points[j]
			dx := b.x - a.x
			dy := b.y - a.y
			// rotate the resulting vector 90-degrees  (x, y) -> anti-clockwise (-y, x), clockwise - (y, -x)
			for _, sign := range []int{1, -1} {
				c := Point{
					a.x - sign*dy,
					a.y + sign*dx,
				}
				d := Point{
					b.x - sign*dy,
					b.y + sign*dx,
				}
				if set[c] && set[d] {
					squares++
				}
			}
		}
	}
	// each square is discovered four times, once for each of its four sides.
	return squares / 4
}

func readInput() []string {
	file, err := os.Open("input")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	var res []string
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "%s", err.Error())
			continue
		}
		res = append(res, scanner.Text())

	}
	return res
}
