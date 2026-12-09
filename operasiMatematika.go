package main

import "fmt"

var saldo = 50000
var hargaBarang = 12000

func main() {
	fmt.Println("Jumlah barang yang bisa dibeli:", saldo/hargaBarang)
	fmt.Println("Total harga barang yang dibeli adalah:", (saldo/hargaBarang)*hargaBarang)
	fmt.Println("Sisa saldo adalah:", saldo%hargaBarang)
}
