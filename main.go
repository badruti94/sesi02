package main

import "fmt"

func main() {
	for tahun := 2020; tahun <= 2026; tahun++ {
		umur := HitungUmur(1999, tahun)
		kategori := KategoriUmur(umur)
		fmt.Printf("Umur : %d. Kategori: %s\n", umur, kategori)
	}
	hasil, sisa := Bagi(10, 3)
	fmt.Printf("Hasil bagi : %d. Sisa hasil bagi : %d\n", hasil, sisa)

	/*
		#OUTPUT

		Umur : 21. Kategori: dewasa
		Umur : 22. Kategori: dewasa
		Umur : 23. Kategori: dewasa
		Umur : 24. Kategori: dewasa
		Umur : 25. Kategori: dewasa
		Umur : 26. Kategori: dewasa
		Umur : 27. Kategori: dewasa
		Hasil bagi : 3. Sisa hasil bagi : 1

	*/
}

func HitungUmur(tahunLahir, tahunSekarang int) int {
	return tahunSekarang - tahunLahir
}

func KategoriUmur(umur int) string {
	if umur < 18 {
		return "anak"
	} else if umur < 60 {
		return "dewasa"
	} else {
		return "lansia"
	}
}

func Bagi(a, b int) (int, int) {
	bagi := a / b
	sisaBagi := a % b
	return bagi, sisaBagi
}
