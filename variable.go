package main

import "fmt"

func main() {
	name := "Maulana Alwi"
	age := 18

	fmt.Println("Hello My Name is", name)
	fmt.Println("Im a", age, "Years old")

	fmt.Println("=== My Full Name")

	// Multiple Variable for Var
	var (
		firstName = "Maulana"
		middleName = "Alwi"
		lastName = "Al-Khatami"
	)

	fmt.Println(firstName)
	fmt.Println(middleName)
	fmt.Println(lastName)

	strVar()
}

func strVar() {
	const firstDatas = "This Data type cannton be changed"
	const secDatas = "Because of the rules of Golang itself"

	fmt.Println(firstDatas)
	fmt.Println(secDatas)

	// Multiple Variable for Const
	const (
		firstName = "Jokowi"
		lastName = "Widodo"
	)

	fmt.Println(firstName)
	fmt.Println(lastName)
}
