package main

import "fmt"

// Konstanta biasa
const phi = 3.14
const aplikasi = "Belajar Golang"

// Tanpa tipe dan dengan tipe
const angka = 10
const umur int = 25

// Grup konstanta
const (
	satu = 1
	dua  = 2
	tiga = 3
)

// iota: nilai berurutan otomatis
const (
	A = iota // 0
	B        // 1
	C        // 2
)

func main() {
	// Konstanta dasar
	fmt.Println(aplikasi, "- phi:", phi)

	// Tanpa tipe bisa dipakai sebagai int atau float64
	var i int = angka
	var f float64 = angka
	fmt.Println("angka sebagai int:", i, "| sebagai float64:", f)
	fmt.Println("umur (int):", umur)

	// Grup dan iota
	fmt.Println("satu, dua, tiga:", satu, dua, tiga)
	fmt.Println("A, B, C:", A, B, C)

	// Variabel boleh diubah, konstanta tidak
	var x = 100
	x = 200
	fmt.Println("variabel x setelah diubah:", x)
	// phi = 3.14159 // ERROR: tidak bisa mengubah konstanta
}
