package main

import "fmt"

func main() {
	var kategori, hari, kelas string
	var usia, jumlah int
	var harga float64

	fmt.Print("Kategori (SU/13+/17+): ")
	fmt.Scanln(&kategori)

	fmt.Print("Usia: ")
	fmt.Scanln(&usia)

	if (kategori == "13+" && usia < 13) || (kategori == "17+" && usia < 17) {
		fmt.Println("Usia tidak memenuhi syarat.")
		return
	}

	fmt.Print("Hari (weekday/weekend): ")
	fmt.Scanln(&hari)

	fmt.Print("Kelas (regular/vip): ")
	fmt.Scanln(&kelas)

	fmt.Print("Jumlah penonton: ")
	fmt.Scanln(&jumlah)

	if kelas == "vip" {
		harga = 70000
	} else {
		harga = 40000
	}

	if hari == "weekend" {
		harga += 15000
	}

	if usia < 12 {
		harga *= 0.8 // diskon 20%
	} else if usia >= 60 {
		harga *= 0.7 // diskon 30%
	}

	total := harga * float64(jumlah)
	fmt.Printf("Total: Rp %.0f\n", total)
}