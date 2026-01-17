package main

import "fmt"

type EmployeeID int
type Salary float64
type Score int
type IsActive bool

const (
	MIN_SCORE_PASS = 75
	BONUS_PERCENT  = 10
	TAX_PERCENT    = 5
)

func main() {
	var id EmployeeID = 1
	name := "Maulana Alwi"
	var baseSalary Salary = 550000
	var performanceScore Score = 90
	var active IsActive = false

	fmt.Println("=== DATA KARYAWAN ===")
	fmt.Println("ID:", id)
	fmt.Println("Nama:", name)
	fmt.Println("Gaji Pokok:", baseSalary)
	fmt.Println("Nilai Kinerja:", performanceScore)
	fmt.Println("Status Aktif:", active)

	salaryFloat := float64(baseSalary)
	scoreInt := int(performanceScore)
	statusActive := bool(active)

	isPassed := scoreInt >= MIN_SCORE_PASS
	eligibleBonus := isPassed && statusActive
	isPromoted := scoreInt > 110

	if isPromoted && !statusActive {
		fmt.Println("\n")
		fmt.Println("Karyawan Tidak Jadi Promosi Karena Si Karyawan Statusnya Tidak Aktif")
	} else {
		fmt.Println("\n")
		fmt.Println("Apakah Karyawan Promosi?", isPromoted)
	}

	var bonus float64 = 0
	if eligibleBonus {
		bonus = salaryFloat * BONUS_PERCENT / 100
	}

	tax := salaryFloat * TAX_PERCENT / 100
	totalSalary := salaryFloat + bonus - tax


	if !statusActive {
		fmt.Println("\n")
		fmt.Println("Status: Karyawan Tidak Aktif")
	} else {
		fmt.Println("\n=== HASIL PERHITUNGAN ===")
		fmt.Println("Lulus Penilaian:", isPassed)
		fmt.Println("Mendapat Bonus:", eligibleBonus)
		fmt.Println("Bonus:", bonus)
		fmt.Println("Pajak:", tax)
		fmt.Println("Gaji Bersih:", totalSalary)

	}

	if isPromoted && statusActive {
		fmt.Println("Selamat, Karyawan dengan nama", name, "Dinyatakan Naik Jabatan dengan Perolehan Nilai:", scoreInt)
	} else if eligibleBonus {
		fmt.Println("Status: Karyawan Berprestasi")
	} else if scoreInt < 50 {
		fmt.Println("Karyawan Dapat SP, Point:", scoreInt)
	}
}
