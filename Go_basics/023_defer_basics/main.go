package main

import (
	"errors"
	"fmt"
)

func main() {

	// defer resp.body.Close()
	// defer is used for some kind of cleanup

	fmt.Println("Case 1: success")

	if err := doWork(true); err != nil {
		fmt.Println("error:", err)
	}

	fmt.Println("case 1: fail early")
	if err := doWork(false); err != nil {
		fmt.Println("error:", err)
	}

}

func doWork(success bool) error {
	// resource related
	// start message -> resource aquired
	// cleanup message -> resource released

	fmt.Println("srart: resource acquired")

	// differ will gurantee this runs at the end of this function

	// runs in poth the paths
	// - success return
	// errors return -- early

	defer fmt.Println("cleanup: resource released")

	if !success {
		return errors.New("Something went wrong, i am returning early")
	}

	fmt.Println("work: doing something important")
	fmt.Println("work: this work is done")

	return nil
}
