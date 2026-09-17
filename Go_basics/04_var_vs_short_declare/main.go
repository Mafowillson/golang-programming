package main

import (
	"fmt"
)

func main() {
	var city string
	city = "London"

	var Channel = "sangam" // inferred to string

	// :=

	subscribers := 5000

	subscribers = subscribers + 1000

	likes, comments := 100, "30"

	fmt.Println(city, Channel, subscribers, likes, comments)
}
