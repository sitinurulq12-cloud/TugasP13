package main

import "fmt"

func luassegitiga(alas float64, tinggi float64) float64 {
	return 0.5 * alas * tinggi
}

func operasi(a, b int) (int, int, int) {
	return a + b, a - b, a * b
}

func main() {
	var a, b float64
	fmt.Print("Masukkan alas segitiga: ")
	fmt.Scanln(&a)
	fmt.Print("Masukkan tinggi segitiga: ")
	fmt.Scanln(&b)
	luas := luassegitiga(a, b)
	fmt.Println("Luas segitiga:", luas)

	operasi := operasi(10, 5)
	fmt.Println("Hasil operasi:", operasi)
}
