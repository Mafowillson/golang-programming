package main

import (
	"fmt"
)

func main() {
	islogged := true // inferred as boolean type
	isAdmin := true
	hasSubscription := false

	// AND &&
	canOpenDashboard := islogged && hasSubscription

	canDeletePost := isAdmin || (islogged && hasSubscription)

	fmt.Println(canOpenDashboard, canDeletePost)

	age := 2

	isAdult := age > 18

	fmt.Println(isAdult)

}
