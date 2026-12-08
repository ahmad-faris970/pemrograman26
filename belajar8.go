package main

import "fmt"

// 1. Fungsi tanpa parameter dan tanpa return
func sapa() {
	fmt.Println("Halo dari fungsi!")
}

// 2. Fungsi dengan parameter
func halo(nama string) {
	fmt.Println("Halo", nama)
}

// Beberapa parameter bertipe sama bisa disingkat: (a, b int)
func tambah(a, b int) {
	fmt.Println("Hasil:", a+b)
}

// 3. Fungsi dengan return value
func kali(a, b int) int {
	return a * b
}

// 4. Multiple return value
func hitung(a, b int) (int, int) {
	return a + b, a * b
}

// 5. Return bernama (cukup tulis return tanpa argumen)
func bagi(a, b int) (hasil int) {
	hasil = a / b
	return
}

func main() {
	fmt.Println("=== 1. Fungsi Dasar ===")
	sapa()

	fmt.Println("\n=== 2. Fungsi dengan Parameter ===")
	halo("Golang")
	tambah(3, 4)

	fmt.Println("\n=== 3. Fungsi dengan Return Value ===")
	hasil := kali(3, 4)
	fmt.Println("3 x 4 =", hasil)

	fmt.Println("\n=== 4. Multiple Return Value ===")
	jumlah, perkalian := hitung(2, 5)
	fmt.Println("Jumlah:", jumlah)
	fmt.Println("Perkalian:", perkalian)

	fmt.Println("\n=== 5. Return Bernama ===")
	fmt.Println("10 / 2 =", bagi(10, 2))

	fmt.Println("\n=== 6. Fungsi sebagai Nilai ===")
	f := func(nama string) {
		fmt.Println("Hai", nama)
	}
	f("Golang")
}
