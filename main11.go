package main

import "fmt"

type Alamat struct {
	Kota  string
	Kecamatan string
}

type Mahasiswa struct {
	Nama   string
	Umur   int
	Alamat Alamat
}

func main() {
	mhs := Mahasiswa{
		Nama: "Mika",
		Umur: 18,
		Alamat: Alamat{
			Kota:  "Polman",
			Kecamatan: "Tutar",
		},
	}

	fmt.Println(mhs.Alamat.Kota) // Output: Mamuju
}