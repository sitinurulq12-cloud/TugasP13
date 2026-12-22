package main

import "fmt"

func hitungdiskon(harga float64, diskon float64) float64 {
	return (harga * diskon / 100)
}
func totalbayar(harga float64, diskon float64) float64 {
	return harga - hitungdiskon(harga, diskon)
}

func main() {
	var harga, diskon float64
	fmt.Print("Masukkan harga barang: ")
	fmt.Scanln(&harga)
	fmt.Print("Masukkan persentase diskon: ")
	fmt.Scanln(&diskon)
	hemat := hitungdiskon(harga, diskon)
	fmt.Println("Jumlah diskon:", hemat)
	total := totalbayar(harga, diskon)
	fmt.Println("Total yang harus dibayar:", total)
}
