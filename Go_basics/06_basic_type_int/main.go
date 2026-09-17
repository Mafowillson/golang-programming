package main

import (
	"fmt"
)

func main() {
	views1 := 1000

	views2 := 2000

	totalviews := views1 + views2

	likes := 100

	likes++

	likes++

	avgviews := totalviews / 2

	fmt.Println(totalviews, likes, avgviews)

	rating1 := 4.5

	rating2 := 5.1

	avgrating := (rating1 + rating2) / 2

	fmt.Println(avgrating)
}
