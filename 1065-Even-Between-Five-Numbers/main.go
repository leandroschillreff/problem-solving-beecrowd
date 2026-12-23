package main

import (
	"fmt"
)

func main() {
	var evenCount int

	for i := 0; i < 5; i++ {
		var number int
		fmt.Scan(&number)

		if number%2 == 0 {
			evenCount++
		}
	}

	fmt.Printf("%d valores pares\n", evenCount)
}
