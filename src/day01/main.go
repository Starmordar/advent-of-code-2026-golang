package main

import (
	"bufio"
	"cmp"
	"fmt"
	"log"
	"os"
	"slices"
	"strconv"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	file, err := os.Open("inputs/day01.txt")
	if err != nil {
		return err
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)
	countMap := make(map[string]int)
	for scanner.Scan() {
		countMap[scanner.Text()]++
	}

	if err := scanner.Err(); err != nil {
		return err
	}

	containerIDs := make([]string, 0, len(countMap))
	for id := range countMap {
		containerIDs = append(containerIDs, id)
	}

	slices.SortFunc(containerIDs, func(a, b string) int {
		return cmp.Compare(countMap[a], countMap[b])
	})

	answer := 1
	for _, id := range containerIDs[:3] {
		val, err := strconv.Atoi(id)
		if err != nil {
			return err
		}

		answer *= val
	}

	fmt.Println(answer)
	return nil
}
