package main

import "fmt"

type User struct {
	Name string
	Age  int
}

func main() {

	u := User{Name: "willson", Age: 30}
	fmt.Println(u.Intro())

}

// val receiver means this method recieves a copy of the User

func (u User) Intro() string {
	return fmt.Sprintf("Hi, I am %s", u.Name)
}
