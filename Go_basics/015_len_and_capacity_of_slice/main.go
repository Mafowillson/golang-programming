package main

import "fmt"

func main() {
	// slice have both len and capacity
	// len has to do with how many element you already have
	// capacity has to do with how many elements you can store

	// make([]T, len, cap)
	scores := make([]int, 0, 5)

	fmt.Println(scores, len(scores), cap(scores))

	scores = append(scores, 100)

	fmt.Println("After appending 100", scores)

	scores = append(scores, 200, 3000)

	fmt.Println("After appending 200, 3000", scores)

	scores = append(scores, 45, 55)
	fmt.Println("After appending 45, 55", scores)

	// if in case we are excedding capacity, go grows the backing array (usally doubles)
	scores = append(scores, 60)
	fmt.Println("after appending 60", scores, len(scores), cap(scores))

	todos := []string{"do youtube", "workout everyday"}

	more := []string{"learn golang"}

	//...
	todos = append(todos, more...)

	fmt.Println(todos)
}
