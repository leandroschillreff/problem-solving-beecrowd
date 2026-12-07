package main

import (
	"fmt"
)

func main() {
	var positiveCount int
	var positiveSum float64

	for i := 0; i < 6; i++ {
		var value float64
		fmt.Scan(&value)

		if value > 0 {
			positiveCount++
			positiveSum += value
		}
	}

	average := positiveSum / float64(positiveCount)

	fmt.Printf("%d valores positivos\n", positiveCount)
	fmt.Printf("%.1f\n", average)
}
