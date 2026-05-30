package main

import (
	"fmt"
	"graphauth/math"
)

func hello(greet string, name string) {
	fmt.Println(greet, name)
}

func goodbye(greet string, name string) {
	fmt.Println(greet, name)
}

func main() {
	hello("Greetings", "Siu Yin")
	goodbye("Goodbye", "Siu Yin")

	fmt.Printf("2 + 3 = %d\n", math.Add(2, 3))
	fmt.Printf("5 - 3 = %d\n", math.Sub(5, 3))
}
