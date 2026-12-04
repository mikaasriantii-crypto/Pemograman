package main

import "fmt"

type Mahasiswa struct {
	Nama string
	Umur int
}

// Method untuk mengubah nama mahasiswa
func (m *Mahasiswa) UbahNama(namaBaru string) {
	m.Nama = namaBaru
}

func main() {
	mhs := Mahasiswa{Nama: "Mika", Umur: 18}
	mhs.UbahNama("Santi")
	fmt.Println(mhs.Nama) // Output: Santi
}