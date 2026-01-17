package main

import "fmt"

func main() {
	var nilaiAkhir = 90
	var absensi = 80

	var luluNilaiAkhir = nilaiAkhir > 80
	var lulusAbsensi = absensi > 80

	var result bool = luluNilaiAkhir && lulusAbsensi
	fmt.Println(result)
}