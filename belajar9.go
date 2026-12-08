package main

import "fmt"

// Tanpa pointer: yang diubah hanya salinan, nilai asli tetap
func ubahTanpaPointer(x int) {
	x = 100
}

// Dengan pointer: yang diubah nilai asli di alamat memorinya
func ubahDenganPointer(x *int) {
	*x = 100
}

func main() {
	// Mengambil alamat variabel (&)
	var angka int = 10
	var ptr *int = &angka

	fmt.Println("Nilai angka :", angka)
	fmt.Println("Alamat angka:", &angka)
	fmt.Println("Pointer ptr :", ptr)

	// Mengakses nilai dari pointer (*)
	fmt.Println("Nilai melalui pointer:", *ptr)

	// Mengubah nilai lewat pointer
	*ptr = 20
	fmt.Println("angka setelah *ptr = 20:", angka)

	// Pointer dan fungsi
	a := 10
	ubahTanpaPointer(a)
	fmt.Println("\nTanpa pointer:", a) // tetap 10

	ubahDenganPointer(&a)
	fmt.Println("Dengan pointer:", a) // jadi 100

	// Pointer dengan new
	baru := new(int)
	*baru = 50
	fmt.Println("\nNilai dari new(int):", *baru)
}
