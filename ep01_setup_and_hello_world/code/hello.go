package main

import (
	"fmt"
	"os"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Println("Hello, World!")
		return
	}
	name := os.Args[1]
	fmt.Printf("Hello, %s!\n", name)
}
