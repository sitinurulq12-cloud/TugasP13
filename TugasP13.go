//Buat 2 jenis function untuk pengukuran suhu.
//1. untuk mengkonversi suhu dari Celcius ke Fahrenheit
//2. Untuk mengkonversi suhu dari Celcius ke Kelvin

//User bisa hanya menginput suhu celcius saja, jadi nanti outputnya adalah :
//1. Berapa suhu dalam F
//2. Berapa suhu dalam K

package main

import "fmt"

func farenheit(c float64) float64 {
	return (c * 9 / 5) + 32
}

func kelvin(c float64) float64 {
	return c + 273.15
}

func main() {
	var suhu float64
	fmt.Println("Siti Nurul Qomariyah")
	fmt.Print("Masukkan suhu dalam Celcius: ")
	fmt.Scan(&suhu)
	fmt.Println("Berapa suhu dalam F:", farenheit(suhu))
	fmt.Println("Berapa suhu dalam K:", kelvin(suhu))
}
