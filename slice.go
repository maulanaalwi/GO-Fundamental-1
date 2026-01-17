package main

import "fmt"

func main() {
	names := [...]string{"Maulana", "Alwi", "Al-Khtamai", "Ahmad", "Haydar", "Ali", "Yahya"}

	slice1 := names[4:6]
	fmt.Println(slice1)
}