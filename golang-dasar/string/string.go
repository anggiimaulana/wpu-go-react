package main

import (
	"fmt"
	"strings"
)

func main() {
	var sNama string = "Anggi Maulana"
	var sUmur int = 19
	sDeskripsi := `Mahasiswa aktif di Politeknik Neger Indramayu
	Program Studi Sistem Informasi Kota Cerdas`

	fmt.Printf("Nama saya %s umur saya %d tahun\n", sNama, sUmur)
	fmt.Printf("Deskripsi saya: %s \n", sDeskripsi)

	text := "Halo, Dunia!"

	// mengubah menjadi huruf kecil
	fmt.Println("Lowercase:", strings.ToLower(text))

	// mengubah menjadi huruf besar
	fmt.Println("Uppercase:", strings.ToUpper(text))

	// mengecek apakah string dimulai "halo"
	fmt.Println("Starts With Halo?", strings.HasPrefix(text, "Halo"))

	// memisahkan string berdasarkan delimiter
	parts := strings.Split("apel,banana,cerry", "-")
	fmt.Println("Split:", parts)

	// mengganti bagian string
	newText := strings.ReplaceAll(text, "Dunia", "Golang")
	fmt.Println("Replace:" ,newText)
}
