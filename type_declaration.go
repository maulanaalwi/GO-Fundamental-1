package main

import "fmt"

func main() {
	type noKTP string

	var myKTP = "12345678"
	var contoh string = "1111111111"
	var contohKTP noKTP = noKTP(contoh)

	fmt.Println(myKTP)
	fmt.Println(contohKTP)
}