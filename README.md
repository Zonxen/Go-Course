# Go Laboratory

Laboratorium pribadi buat belajar Go. Di sini gw nyimpen contoh kecil dan latihan buat nyoba konsep baru, nebak hasilnya, lalu ngecek apakah programnya jalan sesuai dugaan.

## Isi lab

| File | Yang dilatih |
| --- | --- |
| [variable.go](variable.go) | Deklarasi variabel dan mencetak nilainya. |
| [constant.go](constant.go) | Deklarasi konstanta dan bedanya dengan variabel. |
| [conversion.go](conversion.go) | Konversi tipe integer dan mengubah byte dari string menjadi string lagi. |
| [typeDeclaration.go](typeDeclaration.go) | Mendefinisikan tipe sendiri dengan `type`. |
| [operasiMatematika.go](operasiMatematika.go) | Pembagian integer dan sisa bagi buat menghitung jumlah barang dan sisa saldo. |
| [exercises.go](exercises.go) dan [main.go](main.go) | Latihan fungsi `bayar`, kondisi `if`, dan perubahan saldo. |
| [kasirMini.go](kasirMini.go) | Simulasi kasir: cek stok, hitung promo, dan cek saldo sebelum pembayaran. |

## Cara menjalankan

Pastikan [Go](https://go.dev/dl/) sudah terpasang. Dari folder ini, jalankan satu file per perintah:

```sh
go version
go run operasiMatematika.go
go run kasirMini.go
```

File-file di lab ini adalah program terpisah. Masing-masing punya `func main()`, jadi jalankan file yang mau dicoba, bukan semuanya sekaligus.

## Eksperimen: Kasir Mini

Ubah data langsung di kode, tebak hasilnya dulu, lalu jalankan program. Dengan harga satuan Rp12.000 dan stok minimal 4, coba dua kasus ini:

| Jumlah | Saldo awal | Member | Pakai voucher | Hasil yang diharapkan |
| ---: | ---: | :---: | :---: | --- |
| 4 | Rp45.000 | Ya | Tidak | Bayar Rp43.000, sisa Rp2.000. |
| 4 | Rp45.000 | Ya | Ya | Ditolak karena saldo kurang. |

Cuma satu nilai yang berubah: voucher. Tujuan eksperimennya adalah melihat kenapa cek saldo perlu memakai total **setelah** promo dihitung.
