package main

import "fmt"

var saldo = 50000

func bayar(harga int) {
    if saldo >= harga {
        saldo = saldo-harga
        fmt.Println("di dalam if:", saldo)
    }
    fmt.Println("di akhir bayar:", saldo)
}

func main() {
    bayar(20000)
    fmt.Println("di main:", saldo)
}
