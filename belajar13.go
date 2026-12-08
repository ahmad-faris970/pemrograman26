package main

import "fmt"

// Membuat Interface
type Pembayaran interface {
	Bayar()
}

// Struct Tunai
type Tunai struct {
	Jumlah int
}

// Struct Transfer
type Transfer struct {
	Jumlah int
}

// Method Tunai
func (t Tunai) Bayar() {
	fmt.Println("Pembayaran tunai:", t.Jumlah)
}

// Method Transfer
func (t Transfer) Bayar() {
	fmt.Println("Pembayaran transfer:", t.Jumlah)
}

// Fungsi Interface
func ProsesBayar(p Pembayaran) {
	p.Bayar()
}

func main() {
	uang1 := Tunai{Jumlah: 50000}
	uang2 := Transfer{Jumlah: 100000}

	ProsesBayar(uang1)
	ProsesBayar(uang2)
}
