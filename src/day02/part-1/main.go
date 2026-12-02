package main

import (
	"fmt"
	"log"
	"os"
)

const colorCount = 6

func main()  {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error  {
	file, err := os.ReadFile("inputs/day02.txt")
	if err != nil {
		return err
	}

	program := string(file)
	colorPositions := map[int32]int{
		'r': 1, 'o': 2, 'y': 3, 'g': 4, 'b': 5, 'v': 6,
	}

	currentColor, totalDistance := 'r', 0
	for _, nextColor := range program {
		if (currentColor == nextColor) {
			totalDistance += colorCount
			continue
		}
		
		currentPosition, nextPosition := colorPositions[currentColor], colorPositions[nextColor]
		if (currentPosition > nextPosition) {
			totalDistance += colorCount - currentPosition + nextPosition
		} else {
			totalDistance += nextPosition - currentPosition
		}
		currentColor = nextColor
	}

	fmt.Println(totalDistance)

	return nil
}