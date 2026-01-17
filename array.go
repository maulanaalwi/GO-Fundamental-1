package main

import "fmt"

func main() {
	var names [3]string

	names[0] = "Maulana"
	names[1] = "Alwi"
	names[2] = "Al-Khatami"

	fmt.Println(names[0])
	fmt.Println(names[1])
	fmt.Println(names[2])

	var values = [...] int{
		90,
		80,
		70,
		60,
		50,
	}

	fmt.Println(values)
	fmt.Println("lenght", len(values))
}