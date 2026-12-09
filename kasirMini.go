package main

import "fmt"

var saldo = 48000
var hargaBarang = 12000
var stok = 30
var member = true
var voucher = true

func main(){
	var beli=4
	if beli <= stok{
		subtotal:= beli*hargaBarang

		if (member==true || subtotal >= 50000) && voucher==false{
			total:= subtotal-5000
			if total<=saldo{
				saldo = saldo-total
				fmt.Println("subtotal:", subtotal)
				fmt.Println("potongan: 5000")
				fmt.Println("total bayar:", total)
				fmt.Println("sisa saldo:", saldo)
			}else{
				fmt.Println("saldo kurang")
			}
		}else{
			total:=subtotal
			if total<=saldo{
				saldo = saldo-total
				fmt.Println("subtotal:", subtotal)
				fmt.Println("potongan: 0")
				fmt.Println("total bayar:", total)
				fmt.Println("sisa saldo:", saldo)
			}else{
				fmt.Println("saldo kurang")
			}
		}
		
	}else{
		fmt.Println("stok habis brooo!")
	}
}