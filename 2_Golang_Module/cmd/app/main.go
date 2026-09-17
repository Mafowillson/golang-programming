package main

import (
	"fmt"
	"go-module/internal/greet"
)

func main() {
	msg1 := greet.Hello("Willson")

	fmt.Println(msg1)
}
