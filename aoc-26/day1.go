package main

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
)

func getInput(day string) string {
	f := strings.Join([]string{day, ".txt"}, "")
	p := filepath.Join("..\\inputs", f)

	dat, err := os.ReadFile(p)

	if err != nil {
		panic(err)
	}

	return string(dat)
}

func main() {
	input_str := getInput("input")
	fmt.Println(input_str[:1])
	fmt.Println("Part 1: ", part1(input_str))
}

func part1(p string) int {
	a := strings.Split(p, "\r\n")

	m := make(map[string]int)

	for _, val := range a {
		if _, ok := m[val]; ok {
			m[val]++
		} else {
			m[val] = 1
		}
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}

	sort.SliceStable(keys, func(i, j int) bool {
		return m[keys[i]] > m[keys[j]]
	})

	for key, val := range m {
		fmt.Printf("%v: %v\n", key, val)
	}

	solve := 1
	for _, val := range keys[:3] {
		// string to int
		i, err := strconv.Atoi(val)
		if err != nil {
			// ... handle error
			panic(err)
		}

		solve *= int(i)
	}
	fmt.Println(keys)
	fmt.Println(keys[:3])

	// sort.Slice()

	// slices.SortFunc[]()

	return solve
}

func part2(p string) string {
	return ""
}
