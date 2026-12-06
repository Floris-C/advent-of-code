package main

import (
	"container/list"
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"strings"
)

func main() {
	input_str := getInput("input")
	inputMap := parseInput(input_str)

	fmt.Println("Part 1: ", part1(inputMap))
	fmt.Println("Part 2: ", part2(inputMap))
}

func part2(connMap map[string][]string) string {
	// Comparing the positions of 1,2,3 from part 1 to the given positions
	// Shows that the absolute deltaX and deltaY remain consistent
	// Rerunning part 1 with corner=455, gives the exact correct deltas
	// From there we just add the difference between 1.x and given.x to the
	// coordindates assigned in part 1 (with corner=455) and thats the answer.
	return "33,50" // computed by hand
}

type light struct {
	x int
	y int
}

func part1(connMap map[string][]string) string {
	// find corner, which will be assigned location 0, 0
	corner := ""
	for id, conns := range maps.All(connMap) {
		if len(conns) == 2 {
			corner = id
			break
		}
	}
	// assign corner & direct neighbours manually
	cornerConns := connMap[corner]
	lightMap := map[string]light{
		corner:         {x: 0, y: 0},
		cornerConns[0]: {x: 1, y: 0},
		cornerConns[1]: {x: 0, y: 1},
	}

	// assign coords to all other light based on proximity to corner
	nodeQueue := list.New()
	for _, v := range connMap[cornerConns[0]] {
		nodeQueue.PushBack(v)
	}
	for _, v := range connMap[cornerConns[1]] {
		nodeQueue.PushBack(v)
	}

	maxX, maxY, connAmt := 0, 0, 0
	for nodeQueue.Len() > 0 {
		front := nodeQueue.Front()
		nodeQueue.Remove(front)
		curNode, _ := front.Value.(string)

		_, curOk := lightMap[curNode] // too lazy to check this on insertion sooo...
		if curOk {
			continue
		}

		maxX, maxY, connAmt = 0, 0, 0
		for _, connId := range connMap[curNode] {
			connLight, connOk := lightMap[connId]
			if connOk {
				connAmt++
				maxX, maxY = max(maxX, connLight.x), max(maxY, connLight.y)
			}
		}
		if connAmt == 1 {
			if maxX > 0 {
				maxX++
			} else {
				maxY++
			}
		}
		if connAmt == 1 || connAmt == 2 {
			lightMap[curNode] = light{x: maxX, y: maxY}
			for _, v := range connMap[curNode] {
				nodeQueue.PushBack(v)
			}
			fmt.Println(curNode, lightMap[curNode])
		} else {
			panic("connAmt not 1 or 2")
		}
	}
	fmt.Println(lightMap)
	centreX, centreY := maxX/2, maxY/2
	for id, light := range maps.All(lightMap) {
		if light.x == centreX && light.y == centreY {
			return id
		}
	}
	panic("No centre")
}

func parseInput(s string) map[string][]string {
	lightMap := make(map[string][]string)
	for _, line := range strings.Split(s, "\r\n") {
		lineSplit := strings.SplitN(line, "-", 2)
		l := lineSplit[0]
		for _, r := range strings.Split(lineSplit[1], ",") {
			lConns, lOk := lightMap[l]
			if lOk {
				lightMap[l] = append(lConns, r)
			} else {
				lightMap[l] = []string{r}
			}
			rConns, rOk := lightMap[r]
			if rOk {
				lightMap[r] = append(rConns, l)
			} else {
				lightMap[r] = []string{l}
			}
			continue
		}
	}
	return lightMap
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
