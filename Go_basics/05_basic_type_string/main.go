package main

import (
	"fmt"
	"strings"
)

func main() {
	firstName := "Mafo"
	lastName := "Willson"
	fullName := firstName + " " + lastName

	fmt.Println(fullName)

	fmt.Println(strings.ToUpper(fullName))
}
