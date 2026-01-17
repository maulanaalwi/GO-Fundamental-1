package main

import "fmt"

func main() {
	a := 10
	b := 10
	c := 5
	d := 5

	var e = a + b - c*d

	fmt.Println("result =>", e)

	// Augmented Assignments
	var i = 10
	i += 10
	fmt.Println("Result =>", i)
	i += 5
	fmt.Println("Result =>", i)
}