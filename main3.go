package main

import "fmt"

func main(){
	var tipedata = "belajar golang 3"
	fmt.Println(tipedata)
	//tipe data
	var nama string = "mika"
	fmt.Println("nama:", nama)

	var usia int = 18
	fmt.Println("usia:", usia)

	var tinggi float32 = 156
	fmt.Println("tinggi:", tinggi)

	var sudah bool = true
	fmt.Println(sudah)
	//deklarasi tanpa tipe
	nama = "mika belajar"
	umur := 18
	tinggi = 156
	lulus := true

	fmt.Println("nama", nama)
	fmt.Println("umur", umur)
	fmt.Println("tinggi", tinggi)
	fmt.Println(lulus)
	//konversi tipe data
	var x float64 = 10.45
	var y int = int(x)
	fmt.Println("x", x)
	fmt.Println("y", y)
}