package main

import (
	"bufio"
	"fmt"
	"os"
	"slices"
	"strconv"
)

func getSortedFreq(input []int) []int {
	frequency := make(map[int]int)
	for _, num := range input {
		frequency[num]++
	}

	list := []int{}
	for k, v := range frequency {
		inserted := false
		for i := 0; i < len(list); i += 2 {
			if v > list[i+1] {
				list = slices.Insert(list, i, k, v)
				inserted = true
				break
			}
		}
		if !inserted {
			list = append(list, k, v)
		}
	}
	return list
}

func main() {
	file, err := os.Open("input")
	if err != nil {
		panic(err)
	}
	defer file.Close()
	input := []int{}
	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		if err := scanner.Err(); err != nil {
			fmt.Fprintf(os.Stderr, "read: %s\n", err.Error())
			continue
		}
		val, err := strconv.Atoi(scanner.Text())
		if err != nil {
			continue
		}
		input = append(input, val)
	}
	list := getSortedFreq(input)
	size := len(list)
	fmt.Printf("Three Most Common: %d, %d, %d | Multiplication: %d\n", list[0], list[2], list[4], list[0]*list[2]*list[4])
	fmt.Printf("Three Least Common: %d, %d, %d | Multiplication: %d\n", list[size-2], list[size-4], list[size-6],
		list[size-2]*list[size-4]*list[size-6])
}
