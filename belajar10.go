package main

import "fmt"

func main() {
	// ===== 1. Array (ukuran tetap) =====
	fmt.Println("=== 1. Array ===")
	var angka [3]int
	angka[0] = 10
	angka[1] = 20
	angka[2] = 30
	fmt.Println("Array angka:", angka)

	// Langsung isi nilainya
	angka2 := [3]int{10, 20, 30}
	fmt.Println("angka2[1] :", angka2[1]) // 20 (indeks mulai dari 0)

	// ===== 2. Slice (ukuran dinamis) =====
	fmt.Println("\n=== 2. Slice ===")
	daftar := []int{10, 20, 30}
	fmt.Println("daftar[0]:", daftar[0])

	// Menambah elemen dengan append
	daftar = append(daftar, 40)
	fmt.Println("Setelah append:", daftar) // [10 20 30 40]

	// Membuat slice dari array
	arr := [5]int{1, 2, 3, 4, 5}
	potongan := arr[1:4]                       // elemen indeks 1 sampai sebelum 4
	fmt.Println("Slice dari array:", potongan) // [2 3 4]

	// ===== 3. Map (key-value) =====
	fmt.Println("\n=== 3. Map ===")
	nilai := map[string]int{
		"cristina": 90,
		"Budi":     85,
	}
	fmt.Println("Nilai cristina:", nilai["cristina"])

	// Menambah data
	nilai["Citra"] = 88
	fmt.Println("Setelah tambah:", nilai)

	// Menghapus data
	delete(nilai, "Budi")
	fmt.Println("Setelah hapus :", nilai)

	// Cek apakah key ada
	val, ok := nilai["Dina"]
	if ok {
		fmt.Println("Ada:", val)
	} else {
		fmt.Println("Dina tidak ditemukan")
	}
}
