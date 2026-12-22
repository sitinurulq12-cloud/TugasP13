package main

import "fmt"

// Menghitung rata-rata setiap mahasiswa
func rataMahasiswa(m [3][3]int) [3]float64 {
	var hasil [3]float64

	for i := range m {
		total := 0

		for _, nilai := range m[i] {
			total += nilai
		}

		hasil[i] = float64(total) / float64(len(m[i]))
	}

	return hasil
}

// Menghitung rata-rata setiap mata kuliah
func rataMapel(m [3][3]int) [3]float64 {
	var hasil [3]float64

	for j := range m[0] {
		total := 0

		for i := range m {
			total += m[i][j]
		}

		hasil[j] = float64(total) / float64(len(m))
	}

	return hasil
}

// Mencari mahasiswa terbaik
func terbaik(rata [3]float64) int {
	idx := 0

	for i := 1; i < len(rata); i++ {
		if rata[i] > rata[idx] {
			idx = i
		}
	}

	return idx
}

func main() {

	// Matriks nilai mahasiswa
	M := [3][3]int{
		{80, 85, 90},
		{75, 88, 82},
		{90, 92, 85},
	}

	// Menampilkan matriks
	fmt.Println("=== DATA MATRIKS ===")

	for i := 0; i < len(M); i++ {
		for j := 0; j < len(M[i]); j++ {
			fmt.Printf("%d ", M[i][j])
		}
		fmt.Println()
	}

	// Menghitung jumlah seluruh elemen
	total := 0

	for i := 0; i < len(M); i++ {
		for j := 0; j < len(M[i]); j++ {
			total += M[i][j]
		}
	}

	fmt.Println("\nTotal Seluruh Elemen:", total)

	// Menghitung jumlah setiap baris
	fmt.Println("\n=== TOTAL SETIAP BARIS ===")

	for i := 0; i < len(M); i++ {
		total := 0

		for j := 0; j < len(M[i]); j++ {
			total += M[i][j]
		}

		fmt.Printf("Mahasiswa %d: %d\n", i+1, total)
	}

	// Menghitung jumlah setiap kolom
	fmt.Println("\n=== TOTAL SETIAP KOLOM ===")

	for j := 0; j < len(M[0]); j++ {
		total := 0

		for i := 0; i < len(M); i++ {
			total += M[i][j]
		}

		fmt.Printf("Mata Kuliah %d: %d\n", j+1, total)
	}

	// Menentukan nilai terbesar dan terkecil
	maks, min := M[0][0], M[0][0]

	for i := 0; i < len(M); i++ {
		for j := 0; j < len(M[i]); j++ {

			if M[i][j] > maks {
				maks = M[i][j]
			}

			if M[i][j] < min {
				min = M[i][j]
			}
		}
	}

	fmt.Println("\nNilai Terbesar:", maks)
	fmt.Println("Nilai Terkecil:", min)

	// Rata-rata setiap mahasiswa
	fmt.Println("\n=== RATA-RATA MAHASISWA ===")

	rata := rataMahasiswa(M)

	for i, nilai := range rata {
		fmt.Printf("Mahasiswa %d: %.2f\n", i+1, nilai)
	}

	// Rata-rata setiap mata kuliah
	fmt.Println("\n=== RATA-RATA MATA KULIAH ===")

	rataM := rataMapel(M)

	for i, nilai := range rataM {
		fmt.Printf("Mata Kuliah %d: %.2f\n", i+1, nilai)
	}

	// Mencari mahasiswa terbaik
	idx := terbaik(rata)

	fmt.Printf("\nMahasiswa Terbaik: Mahasiswa %d\n", idx+1)
	fmt.Printf("Nilai Rata-rata: %.2f\n", rata[idx])

	// Penjumlahan dua matriks
	a := [3][3]int{
		{80, 85, 90},
		{75, 88, 82},
		{90, 92, 85},
	}

	b := [3][3]int{
		{5, 6, 7},
		{8, 9, 10},
		{11, 12, 13},
	}

	var hasiljumlah [3][3]int

	for i := range a {
		for j := range a[i] {
			hasiljumlah[i][j] = a[i][j] + b[i][j]
		}
	}

	fmt.Println("\nHasil Penjumlahan Matriks:", hasiljumlah)

	// Transpose matriks
	var t [3][3]int

	for i := range M {
		for j := range M[i] {
			t[j][i] = M[i][j]
		}
	}

	fmt.Println("Transpose Matriks:", t)

	// Perkalian matriks
	var hasilperkalian [3][3]int

	for i := 0; i < 3; i++ {
		for j := 0; j < 3; j++ {
			for k := 0; k < 3; k++ {
				hasilperkalian[i][j] += a[i][k] * b[k][j]
			}
		}
	}

	fmt.Println("Hasil Perkalian Matriks:", hasilperkalian)
}
