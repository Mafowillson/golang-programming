package main

import "fmt"

func main() {
	// store the memory address of any value

	// &x -> address of x (makes a pointer)

	// *p -> deref(go to that address and read/write)

	score := 10
	fmt.Println("Before", score)

	addScore(&score)

	fmt.Println("After", score)
}

func addScore(score *int) {
	*score = *score + 5
}
