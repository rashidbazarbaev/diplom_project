package main

import (
	"fmt"
)

func main() {
	defer func() {
		fmt.Println("Defer 1")
	}()

	fmt.Println("Hello")
	fmt.Println("World")

	defer func() {
		fmt.Println("Defer 2")
	}()
}
