package main

import "fmt"

func main() {
	var nama, pendidikan, pengalaman string
	var tulis, wawancara, keterampilan int
	var rataRata float64

	fmt.Println("SELEKSI PENERIMAAN KARYAWAN BARU")

	fmt.Print("Nama: ")
	fmt.Scan(&nama)

	fmt.Print("Pendidikan (SMA/D3/S1/S2/S3): ")
	fmt.Scan(&pendidikan)

	fmt.Print("Pengalaman (Ada/Tidak): ")
	fmt.Scan(&pengalaman)

	fmt.Print("Tes tertulis: ")
	fmt.Scan(&tulis)

	fmt.Print("Wawancara: ")
	fmt.Scan(&wawancara)

	fmt.Print("Tes keterampilan: ")
	fmt.Scan(&keterampilan)

	rataRata = float64(tulis+wawancara+keterampilan) / 3

	fmt.Println("\nHASIL SELEKSI")
	fmt.Println("Nama:", nama)
	fmt.Println("Pendidikan:", pendidikan)
	fmt.Println("Pengalaman:", pengalaman)
	fmt.Println("Rata-rata:", rataRata)

	if (pendidikan == "S1" || pendidikan == "S2" || pendidikan == "S3") &&
		tulis >= 75 && wawancara >= 75 && keterampilan >= 75 {
		fmt.Println("Status: DITERIMA")
	} else {
		fmt.Println("Status: TIDAK DITERIMA")
	}
}
