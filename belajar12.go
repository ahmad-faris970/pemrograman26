package main

import "fmt"

// Membuat Struct
type Mahasiswa struct {
	Nama string
	Umur int
}

// Membuat Method
func (m Mahasiswa) Perkenalan() {
	fmt.Println("Halo, nama saya", m.Nama)
	fmt.Println("Umur saya", m.Umur, "tahun")
}

// Method dengan Return Value
func (m Mahasiswa) TahunLahir() int {
	return 2026 - m.Umur
}

// Method untuk mengubah nama
func (m *Mahasiswa) UbahNama(nama string) {
	m.Nama = nama
}

func main() {
	mhs := Mahasiswa{
		Nama: "Ahmad",
		Umur: 20,
	}

	mhs.Perkenalan()

	fmt.Println("Perkiraan tahun lahir:", mhs.TahunLahir())

	mhs.UbahNama("Faris")

	fmt.Println("Nama setelah diubah:", mhs.Nama)
}
