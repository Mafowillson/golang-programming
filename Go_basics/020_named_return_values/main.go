package main

import "fmt"

func divide(a int, b int) (mafo int, willson int) {
	mafo = a / b
	willson = a + b

	return
}

func main() {
	q, r := divide(10, 10)

	fmt.Println(q, r)
}
