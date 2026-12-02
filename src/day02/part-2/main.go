package main

import (
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
)

const colorCount = 6

var colors = []rune{'r', 'o', 'y', 'g', 'b', 'v'}

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.ReadFile("inputs/day02.txt")
	if err != nil {
		return err
	}

	program := strings.TrimSpace(string(file))

	colorCounts := make(map[rune]int)
	for _, color := range program {
		colorCounts[color]++
	}

	currentColor, totalDistance := 'r', 0
	for len(colorCounts) > 0 {
		nextColor, distance := getNextColor(colorCounts, currentColor)
		totalDistance += distance + (colorCounts[nextColor]-1)*colorCount

		delete(colorCounts, nextColor)
		currentColor = nextColor
	}

	fmt.Println(totalDistance)

	return nil
}

func getNextColor(colorCounts map[rune]int, currentColor rune) (rune, int) {
	nextColor, nextColorIdx := currentColor, slices.Index(colors, currentColor)

	for step := range colorCount {
		if _, ok := colorCounts[nextColor]; ok {
			return nextColor, colorCount - step
		}

		nextColorIdx = (nextColorIdx - 1 + colorCount) % colorCount
		nextColor = colors[nextColorIdx]
	}

	return 0, 0
}
