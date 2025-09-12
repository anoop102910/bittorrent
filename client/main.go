package main

import (
	"fmt"
	"sync"
)

var fileName string

var wg sync.WaitGroup

func main() {
	fmt.Println("What to you want - seed or leech")

	var res string
	fmt.Scanln(&res)

	switch res {
	case "seed":
		seed()
	case "leech":
		leech()
	default:
		fmt.Println("I think u made a mistake bullshit")
	}

	wg.Wait()

}
