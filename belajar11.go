package main

import "fmt"

// 1. Membuat Struct Alamat
type Alamat struct {
	Kota  string
	Jalan string
}

// 2. Membuat Struct Mahasiswa
type Mahasiswa struct {
	Nama   string
	Umur   int
	Aktif  bool
	Alamat Alamat
}

// 3. Fungsi Pointer ke Struct
func ubahUmur(m *Mahasiswa) {
	m.Umur = 25
}

func main() {

	// 4. Membuat variabel dari Struct
	var mhs1 Mahasiswa

	mhs1.Nama = "cristina"
	mhs1.Umur = 20
	mhs1.Aktif = true

	fmt.Println("=== DATA MAHASISWA 1 ===")
	fmt.Println("Nama:", mhs1.Nama)
	fmt.Println("Umur:", mhs1.Umur)
	fmt.Println("Aktif:", mhs1.Aktif)

	// 5. Struct Literal (langsung isi)
	mhs2 := Mahasiswa{
		Nama:  "leina",
		Umur:  18,
		Aktif: false,
	}

	fmt.Println("\n=== DATA MAHASISWA 2 ===")
	fmt.Println("Nama:", mhs2.Nama)
	fmt.Println("Umur:", mhs2.Umur)
	fmt.Println("Aktif:", mhs2.Aktif)

	// 6. Struct di dalam Struct
	mhs3 := Mahasiswa{
		Nama:  "hina",
		Umur:  21,
		Aktif: true,
		Alamat: Alamat{
			Kota:  "Makassar",
			Jalan: "Jl. Merdeka",
		},
	}

	fmt.Println("\n=== DATA MAHASISWA 3 ===")
	fmt.Println("Nama:", mhs3.Nama)
	fmt.Println("Umur:", mhs3.Umur)
	fmt.Println("Kota:", mhs3.Alamat.Kota)
	fmt.Println("Jalan:", mhs3.Alamat.Jalan)

	// 7. Pointer ke Struct
	fmt.Println("\n=== MENGUBAH UMUR ===")
	fmt.Println("Umur sebelum diubah:", mhs3.Umur)

	ubahUmur(&mhs3)

	fmt.Println("Umur setelah diubah:", mhs3.Umur)
}
