package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	// day := "y15d10"
	// prompt := getInput(day)
	prompt := "1113122113"
	part1(prompt)
	part2(prompt)
}

// 237746 too low
// 360154

func part1(p string) {
	fmt.Println(p)
	for i := range 20 {
		p = iter(p)
		// fmt.Println(i, p)
		fmt.Println(i, len(p), p)
	}

	fmt.Println(len(p))
}

func part2(p string) {
	panic("Part 2 unimplemented")
}

func iter(s string) string {
	held := ' '
	count := 0
	ns := ""

	for pos, char := range s {
		if pos == 0 {
			held = char
			count = 1
			continue
		}

		if char == held {
			count += 1
			continue
		}

		// aka char != held
		ns += strconv.Itoa(count) + string(held)
		held = char
		count = 1
	}
	ns += strconv.Itoa(count) + string(held)

	return ns

}

func getInput(day string) []string {
	f := strings.Join([]string{day, ".txt"}, "")
	p := filepath.Join(".\\.\\inputs", f)
	fmt.Println("importing: ", p)

	dat, err := os.ReadFile(p)
	if err != nil {
		panic(err)
	}

	lines := strings.Split(string(dat), "\r\n")
	return lines
}
