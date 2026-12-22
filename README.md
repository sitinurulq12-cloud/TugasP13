# Tugas Pertemuan 13 - Konversi Suhu (Go)

Program sederhana menggunakan bahasa pemrograman **Go (Golang)** untuk mengonversi nilai suhu dari satuan **Celcius** ke **Fahrenheit** dan **Kelvin** dengan memanfaatkan beberapa *function*.

## Deskripsi Program
Pengguna hanya perlu memasukkan satu nilai suhu dalam derajat **Celcius**. Program kemudian akan memanggil dua fungsi untuk menghitung dan menampilkan hasil konversinya secara otomatis:
1. `farenheit(c float64) float64`: Mengonversi Celcius ke Fahrenheit dengan rumus `(c * 9 / 5) + 32`.
2. `kelvin(c float64) float64`: Mengonversi Celcius ke Kelvin dengan rumus `c + 273.15`.

## Cara Menjalankan Program
Pastikan Go sudah terinstal di komputer kamu.

1. Buka terminal pada folder tempat file `TugasP13.go` berada.
2. Jalankan perintah berikut:
   ```bash
   go run TugasP13.go