package main

import (
	"container/list"
	"fmt"
	"maps"
	"math"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	input_str := getInput("input")
	fmt.Printf("Input preview: %v\n\n", input_str)
	input_slc := strings.Split(input_str, " ")
	fmt.Printf("Parse preview: %v (first item `%v`)\n\n", input_slc, input_slc[0])

	fmt.Println("Part 1: ", part1(input_slc))
	fmt.Println("Part 2: ", part2(input_slc))
}

func part2(input_slc []string) int {
	known_values := map[int]bool{0: true}
	unchecked_values := list.New()
	unchecked_values.PushBack(0)
	for unchecked_values.Len() > 0 {
		front := unchecked_values.Front()
		unchecked_values.Remove(front)
		val, _ := front.Value.(int)
		for _, op := range input_slc {
			new_val := solver(val, op)
			if new_val > 9999 {
				continue
			}
			_, okNew := known_values[new_val]
			if !okNew {
				known_values[new_val] = true
				unchecked_values.PushBack(new_val)
			} else {
			}
		}
	}

	sum := 0
	for val := range maps.Keys(known_values) {
		sum += val
	}
	return sum
}

func part1(input_slc []string) int {
	current_values := map[int]bool{0: true}
	new_values := make(map[int]bool)
	for range 3 {
		new_values = make(map[int]bool)
		for val := range maps.Keys(current_values) {
			for _, op := range input_slc {
				new_values[solver(val, op)] = true
			}
		}
		current_values = new_values
	}
	sum := 0
	for val := range maps.Keys(current_values) {
		sum += val
	}
	return sum
}

func solver(val int, op string) int {
	if len(op) == 3 {
		new_digit := int(op[1] - '0')
		if val == 0 {
			return new_digit
		}
		return (val * 10) + new_digit
	} else if op[1] == '*' {
		mult := int(op[2] - '0')
		return val * mult
	} else if op[1] == '/' {
		div := int(op[2] - '0')
		return val / div
	} else if op[2:4] == "->" {
		from, to := op[1], op[4]
		val_str := strconv.Itoa(val)
		val_str = strings.ReplaceAll(val_str, string(from), string(to))
		new_val, _ := strconv.Atoi(val_str)
		return new_val
	} else if op == "[oct]" {
		octalStr := strconv.FormatInt(int64(val), 8)
		octal_int, _ := strconv.Atoi(octalStr)
		return octal_int
	} else if op == "[bksp]" {
		if val == 0 {
			return 0
		}
		val_str := strconv.Itoa(val)
		val_str = val_str[:len(val_str)-1]
		new_val, _ := strconv.Atoi(val_str)
		return new_val
	}
	panic("cant solve")
}

func powInt(x, y int) int {
	return int(math.Pow(float64(x), float64(y)))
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
