package main

import "fmt"

// struct groups related fields into one type
type User struct {
	ID    int
	Name  string
	Email string
	Age   int
}

func main() {
	u1 := User{
		ID:    1,
		Name:  "mafo",
		Email: "mafo@gmail.com",
		Age:   30,
	}

	fmt.Println(u1, u1.ID, u1.Email)
	// struct fields are mutable by default
	u1.Age = 50

	fmt.Println(u1)

	u2 := User{
		Name:  "John",
		Email: "John@gmail.com",
	}

	fmt.Println("Partial user", u2)
}
