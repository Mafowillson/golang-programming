package main

import "fmt"

func main() {
	// map[keyType] valueType
	ages := map[string]int{
		"mafo": 65,
		"john": 35,
	}

	fmt.Println(ages["mafo"], len(ages))

	// make(map[K]V)

	var scores map[string]int // nil map
	fmt.Println(scores, scores["a"])

	scores = make(map[string]int)

	scores["math"] = 90

	fmt.Println(scores)

	users := map[string]string{
		"u1": "mafo",
		"u2": "willson",
		"u3": "willy",
	}

	fmt.Println(users)

	delete(users, "u2")
	delete(users, "u100") // no error

	fmt.Println(users)
}
