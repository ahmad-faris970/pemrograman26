package main

import "fmt"

func main() {
	// Data contoh: daftar mahasiswa dan nilainya
	namaList := []string{"faris", "cristina", "asep", "kuro"}
	nilaiList := []int{92, 78, 85, 60}

	// ===== for range + if / else if / else =====
	// Menentukan grade tiap mahasiswa
	fmt.Println("=== Daftar Nilai ===")
	for i, nama := range namaList {
		nilai := nilaiList[i]
		grade := ""

		if nilai >= 90 {
			grade = "A"
		} else if nilai >= 80 {
			grade = "B"
		} else if nilai >= 70 {
			grade = "C"
		} else {
			grade = "D"
		}

		fmt.Printf("%d. %s -> %d (%s)\n", i+1, nama, nilai, grade)
	}

	// ===== for range dengan _ (hanya butuh nilai) =====
	jumlah := 0
	for _, n := range nilaiList {
		jumlah += n
	}
	fmt.Println("Rata-rata:", jumlah/len(nilaiList))

	// ===== switch =====
	fmt.Println("\n=== Jadwal Kuliah ===")
	hari := "Jumat"

	switch hari {
	case "Senin", "Selasa":
		fmt.Println("Kuliah pagi")
	case "Rabu", "Kamis", "Jumat":
		fmt.Println("Kuliah siang")
	case "Sabtu", "Minggu":
		fmt.Println("Libur")
	default:
		fmt.Println("Hari tidak dikenal")
	}

	// ===== for standar: hitung mundur =====
	fmt.Println("\n=== Hitung Mundur ===")
	for i := 3; i > 0; i-- {
		fmt.Println(i)
	}
	fmt.Println("Mulai!")

	// ===== for tanpa kondisi (infinite loop) + break =====
	fmt.Println("\n=== Loop Tanpa Kondisi ===")
	hitung := 0
	for {
		hitung++
		fmt.Println("Putaran ke-", hitung)
		if hitung == 3 {
			break
		}
	}

	// ===== range pada string =====
	fmt.Println("\n=== Range pada String ===")
	for _, huruf := range "Go" {
		fmt.Println(string(huruf))
	}
}
