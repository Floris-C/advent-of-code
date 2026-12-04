package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	input_str := getInput("input")
	fmt.Println("Input preview: ", input_str[:20])
	// fmt.Println(strings.)
	// input_str = "vvvvvv"
	fmt.Println("Part 1: ", part1(input_str))
	fmt.Println("Part 2: ", part2(input_str))
}

func part2(p string) int {
	return (len(p) * 6) - 5
}

func part1(p string) int {
	total_dist := 0
	cur_loc := 'r'
	for _, d := range p {
		// fmt.Println(string(cur_loc), string(d), get_dist(cur_loc, d))
		total_dist += get_dist(cur_loc, d)
		cur_loc = d

	}
	return total_dist
}

func get_dist(s rune, e rune) int {
	lights := "roygbv"
	si, ei := 0, 0
	for i, v := range lights {
		if v == s {
			si = i
		}
		if v == e {
			ei = i
		}
	}
	dist := ei - si
	if dist <= 0 {
		dist += 6
	}
	return dist

}

func getInput(day string) string {
	f := strings.Join([]string{day, ".txt"}, "")
	p := filepath.Join("..\\inputs", f)
	fmt.Println(p)

	dat, err := os.ReadFile(p)

	if err != nil {
		panic(err)
	}

	return string(dat)
}
