package main

import "fmt"

// ===== 6. Variabel di luar fungsi =====
// Di luar fungsi hanya boleh pakai keyword var (tidak boleh :=)
var versi = "1.0.0"
var namaAplikasi string = "Belajar Golang Dasar"

func main() {
	// ===== 1. Deklarasi dengan keyword var =====
	fmt.Println("=== 1. Keyword var ===")
	var nama string = "Golang"
	var umur int = 25
	fmt.Println("Nama:", nama)
	fmt.Println("Umur:", umur)

	// Deklarasi tanpa nilai awal -> otomatis memakai zero value
	var status bool
	var angka int
	var teks string
	fmt.Println("Zero value bool  :", status)    // false
	fmt.Println("Zero value int   :", angka)     // 0
	fmt.Printf("Zero value string : %q\n", teks) // "" (string kosong)

	// ===== 2. Type inference =====
	fmt.Println("\n=== 2. Type Inference ===")
	var kota = "Jakarta" // otomatis bertipe string
	var harga = 15000    // otomatis bertipe int
	var suhu = 36.5      // otomatis bertipe float64
	fmt.Printf("kota  = %s (tipe: %T)\n", kota, kota)
	fmt.Printf("harga = %d (tipe: %T)\n", harga, harga)
	fmt.Printf("suhu  = %.1f (tipe: %T)\n", suhu, suhu)

	// ===== 3. Short declaration (:=) =====
	// Hanya bisa dipakai di dalam fungsi, dan paling umum dipakai
	fmt.Println("\n=== 3. Short Declaration ===")
	judul := "Belajar Golang"
	nilai := 90
	fmt.Println("Judul:", judul)
	fmt.Println("Nilai:", nilai)

	// ===== 4. Multiple declaration =====
	fmt.Println("\n=== 4. Multiple Declaration ===")
	var a, b, c int = 1, 2, 3
	fmt.Println("a, b, c =", a, b, c)

	x, y, z := "A", "B", "C"
	fmt.Println("x, y, z =", x, y, z)

	// ===== 5. Mengganti nilai variabel =====
	fmt.Println("\n=== 5. Mengganti Nilai Variabel ===")
	var jumlah int = 10
	fmt.Println("Jumlah awal :", jumlah)
	jumlah = 15 // pakai =, bukan :=
	fmt.Println("Jumlah baru :", jumlah)

	// jumlah := 20 // ERROR: no new variables on left side of :=

	// ===== 6. Variabel di luar fungsi =====
	fmt.Println("\n=== 6. Variabel di Luar Fungsi ===")
	fmt.Println("Aplikasi:", namaAplikasi)
	fmt.Println("Versi   :", versi)
}
