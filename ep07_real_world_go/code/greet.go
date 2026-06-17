package greet

import "fmt"

// Hello returns a greeting for the given name.
// If name is empty, it returns "Hello, World!".
func Hello(name string) string {
	if name == "" {
		return "Hello, World!"
	}
	return fmt.Sprintf("Hello, %s!", name)
}

// Greet prints a greeting to stdout.
func Greet(name string) {
	fmt.Println(Hello(name))
}
