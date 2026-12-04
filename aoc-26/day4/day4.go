package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	input_str := getInput("y26d04")
	fmt.Println("Input preview:\n", input_str[:33], "\n")

	input_slc := strings.Split(input_str, "\r\n")

	fmt.Println("Part 1: ", part1(input_slc))
	fmt.Println("Part 2: ", part2(input_slc))
}

func part2(input_slc []string) int {
	code := strings.Join(input_slc, "")
	pattern := find_pattern_1(code)
	// fmt.Printf("Code: %v ; Pattern: %v ; Len: %v\n", code, pattern, len(pattern))
	return len(pattern)
}

func part1(input_slc []string) int {
	total_instructions := 0
	pattern := ""
	for _, code := range input_slc {
		pattern = find_pattern_1(code)
		total_instructions += len(pattern)
		// fmt.Printf("Code: %v ; Pattern: %v ; Len: %v\n", code, pattern, len(pattern))
	}
	return total_instructions
}

func find_pattern_1(code string) string {
	pattern := code[:1]
	for i := range code {
		pattern = code[:i+1]
		if check_pattern_valid(code, pattern) {
			return pattern
		}
	}
	panic("Escaped find pattern 1 loop")
}

func check_pattern_valid(code, pattern string) bool {
	pattern_slc := []rune(pattern)
	pi := 0
	pe := '?'
	for ci, ce := range code { // code_index, code_element
		pi = ci % len(pattern_slc) // pattern_index
		pe = rune(pattern_slc[pi]) // pattern_element
		if ce == '?' {             // ignore wildcards in code
			continue
		} else if pe == '?' { // consume wildcards in pattern if required
			pattern_slc[pi] = ce
		} else if ce != pe { // if no wildcards and no match, pattern is invalid
			return false
		}
	}
	return true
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
