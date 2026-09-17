package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {
	u := User{ Name: "willson", Age: 30 }
	fmt.Println("Before", u.Age)

	u.Birthday()

	fmt.Print("After", u.Age)
}

func (u *User) Birthday() {

	u.Age++
}
