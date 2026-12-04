package main

import (
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	input_str := getInput("input")
	fmt.Println("Input preview:\n", input_str[:33], "\n")

	input_slc := strings.Split(input_str, "\r\n")

	fmt.Println("Part 1: ", part1(input_slc))
	fmt.Println("Part 2: ", part2(input_slc))
	fmt.Println("Part 2_tl: ", part2_tl(input_slc))
}

func part2(input_slc []string) int {
	// failed naive method
	squares := 0
	row2_start := 0
	dx, dy := 0, 0
	x3, y3, x4, y4 := 0, 0, 0, 0
	for y1, row1 := range input_slc {
		for x1, c1 := range row1 {
			if c1 != '#' {
				continue
			}

			for y2, row2 := range input_slc[y1:] {
				y2 = y2 + y1
				if y2 != y1 {
					row2_start = 0
				} else {
					row2_start = x1 + 1
				}
				for x2, c2 := range row2[row2_start:] {
					x2 = x2 + row2_start
					dx, dy = x2-x1, y2-y1
					if c2 != '#' {
						continue
					}

					if x2 == x1 || math.Abs(float64(dx)) == math.Abs(float64(dy)) {
						continue
					}

					if dx > 0 {
						dy = dy * -1
					}

					x3, y3 = x1+dy, y1+dx
					x4, y4 = x2+dy, y2+dx

					// fmt.Printf("tr(%v, %v) tl(%v, %v) br(%v, %v) bl(%v, %v)", x1, y1, x2, y2, x3, y3, x4, y4)
					// fmt.Print(" $ ", dx, dy)

					if is_hash(input_slc, x3, y3) && is_hash(input_slc, x4, y4) {
						squares++
						// fmt.Printf("tr(%v, %v) tl(%v, %v) br(%v, %v) bl(%v, %v)", x1, y1, x2, y2, x1+dy, y1+dx, x2+dy, y2+dx)
						// fmt.Print(" HIT")
					}
					// fmt.Println()
				}
			}
		}
	}
	return squares
}

func part2_tl(input_slc []string) int {
	// method is based on guaranteeing point 1 is always the (upper) left corner.
	squares := 0
	dx, dy := 0, 0
	x3, y3, x4, y4 := 0, 0, 0, 0
	for y1, row1 := range input_slc {
		for x1, c1 := range row1 {
			if c1 != '#' {
				continue
			}

			for y2, row2 := range input_slc {
				for x2, c2 := range row2[x1+1:] {
					x2 = x2 + x1 + 1
					dx, dy = x2-x1, y2-y1

					if c2 != '#' {
						continue
					}

					if dx > 0 {
						dy = dy * -1
					}
					x3, y3 = x1+dy, y1+dx
					x4, y4 = x2+dy, y2+dx

					if x1 > x2 || x1 > x3 {
						continue
					}
					if is_hash(input_slc, x3, y3) && is_hash(input_slc, x4, y4) {
						squares++
					}
				}
			}
		}
	}
	return squares
}

func is_hash(input_slc []string, x int, y int) bool {
	return (y >= 0 && y < len(input_slc) &&
		x >= 0 && x < len(input_slc[y]) &&
		input_slc[y][x] == '#')
}

func part1(input_slc []string) int {
	squares := 0
	for y, row := range input_slc {
		for xl, cl := range row {
			if cl == '.' {
				continue
			}
			for xr, cr := range row[xl+1:] {
				xr = xr + xl + 1
				if cr == '.' {
					continue
				}
				d := xr - xl
				// fmt.Println(xl, string(cl), xr, string(cr), y+d)
				if y+d >= len(input_slc) {
					continue
				}
				if (input_slc[y+d][xl] == '#') && (input_slc[y+d][xr] == '#') {
					squares++
				}
			}
		}
	}
	return squares
}

func getInput(day string) string {
	f := strings.Join([]string{day, ".txt"}, "")
	p := filepath.Join("..\\..\\inputs", f)
	fmt.Println(p)

	dat, err := os.ReadFile(p)

	if err != nil {
		panic(err)
	}

	return string(dat)
}
