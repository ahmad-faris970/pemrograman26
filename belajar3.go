package main

import "fmt"

func main() {
	var usia int = 18
	var tinggi float32 = 175.5
	var nama string = "faris"

	pesan := `Halo,
Ini adalah teks
dengan banyak baris yess siiir.`

	fmt.Println("Usia:", usia)
	fmt.Println("Tinggi:", tinggi)
	fmt.Println("Nama:", nama)
	fmt.Println(pesan)
}
