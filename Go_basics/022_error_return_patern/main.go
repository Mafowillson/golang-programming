package main

import (
	"fmt"
	"log"
	"strconv"
)

func main() {

	// go dont use exceptions for normal failures
	// functions -> return errors as normal return values

	// value, err := something()
	// if err != nil {handle the err}

	if err := run(); err != nil {
		log.Fatal(err)
	}

}

func run() error {

	input := "7"

	level, err := parseLevel(input)

	if err != nil {
		return err
	}

	fmt.Println("Selected level", level)

	return nil
}

func parseLevel(s string) (int, error) {
	// (value, err)
	// nil error -> success
	// non nil -> failure

	// pattern
	n, err := strconv.Atoi(s)

	if err != nil {
		return 0, fmt.Errorf("Level must be a number")
	}

	if n < 1 || n > 5 {
		return 0, fmt.Errorf("Level must be 1 and 5")
	}

	return n, nil
}
