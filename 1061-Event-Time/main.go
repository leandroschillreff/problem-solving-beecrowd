package main

import (
	"fmt"
)

func main() {
	var startDay, startHour, startMinute, startSecond int
	var endDay, endHour, endMinute, endSecond int

	fmt.Scanf("Dia %d\n", &startDay)
	fmt.Scanf("%d : %d : %d\n", &startHour, &startMinute, &startSecond)
	fmt.Scanf("Dia %d\n", &endDay)
	fmt.Scanf("%d : %d : %d", &endHour, &endMinute, &endSecond)

	const (
		secondsPerMinute = 60
		secondsPerHour   = 60 * secondsPerMinute
		secondsPerDay    = 24 * secondsPerHour
	)

	startTotalSeconds := startDay*secondsPerDay +
		startHour*secondsPerHour +
		startMinute*secondsPerMinute +
		startSecond

	endTotalSeconds := endDay*secondsPerDay +
		endHour*secondsPerHour +
		endMinute*secondsPerMinute +
		endSecond

	durationSeconds := endTotalSeconds - startTotalSeconds

	days := durationSeconds / secondsPerDay
	remaining := durationSeconds % secondsPerDay

	hours := remaining / secondsPerHour
	remaining %= secondsPerHour

	minutes := remaining / secondsPerMinute
	seconds := remaining % secondsPerMinute

	fmt.Printf("%d dia(s)\n", days)
	fmt.Printf("%d hora(s)\n", hours)
	fmt.Printf("%d minuto(s)\n", minutes)
	fmt.Printf("%d segundo(s)\n", seconds)
}
