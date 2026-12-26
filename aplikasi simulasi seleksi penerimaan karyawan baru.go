package main

import "fmt"

func main() {
    var nama, pendidikan, status string
    var pengalaman int
    var tulis, wawancara, keterampilan float64
    var skorPend, skorPeng, nilaiAkhir float64

    fmt.Println("==========================================")
    fmt.Println("APLIKASI SIMULASI SELEKSI PENERIMAAN")
    fmt.Println("KARYAWAN BARU")
    fmt.Println("==========================================")

    // Input data calon karyawan
    fmt.Print("Nama calon karyawan: ")
    fmt.Scan(&nama)

    fmt.Print("Pendidikan (SMA/SMK/D3/S1/S2): ")
    fmt.Scan(&pendidikan)

    fmt.Print("Pengalaman kerja (tahun): ")
    fmt.Scan(&pengalaman)

    fmt.Print("Nilai tes tertulis: ")
    fmt.Scan(&tulis)

    fmt.Print("Nilai wawancara: ")
    fmt.Scan(&wawancara)

    fmt.Print("Nilai tes keterampilan: ")
    fmt.Scan(&keterampilan)

    // Menentukan skor pendidikan
    if pendidikan == "S2" {
        skorPend = 100
    } else if pendidikan == "S1" {
        skorPend = 85
    } else if pendidikan == "D3" {
        skorPend = 70
    } else if pendidikan == "SMA" || pendidikan == "SMK" {
        skorPend = 55
    } else {
        skorPend = 0
    }

    // Menentukan skor pengalaman kerja
    if pengalaman >= 5 {
        skorPeng = 100
    } else if pengalaman >= 3 {
        skorPeng = 85
    } else if pengalaman >= 1 {
        skorPeng = 70
    } else {
        skorPeng = 50
    }

    // Menghitung nilai akhir berdasarkan bobot
    nilaiAkhir = (skorPend * 0.15) +
        (skorPeng * 0.15) +
        (tulis * 0.25) +
        (wawancara * 0.20) +
        (keterampilan * 0.25)

    // Menentukan status seleksi
    if tulis >= 60 && wawancara >= 60 &&
        keterampilan >= 60 && nilaiAkhir >= 75 {
        status = "DITERIMA"
    } else {
        status = "TIDAK DITERIMA"
    }

    // Menampilkan hasil seleksi
    fmt.Println("\n==========================================")
    fmt.Println("HASIL SELEKSI CALON KARYAWAN")
    fmt.Println("==========================================")
    fmt.Println("Nama                 :", nama)
    fmt.Println("Pendidikan           :", pendidikan)
    fmt.Println("Pengalaman Kerja     :", pengalaman, "tahun")
    fmt.Println("Skor Pendidikan      :", skorPend)
    fmt.Println("Skor Pengalaman      :", skorPeng)
    fmt.Println("Nilai Tes Tertulis   :", tulis)
    fmt.Println("Nilai Wawancara      :", wawancara)
    fmt.Println("Nilai Keterampilan   :", keterampilan)
    fmt.Printf("Nilai Akhir          : %.2f\n", nilaiAkhir)
    fmt.Println("------------------------------------------")
    fmt.Println("STATUS SELEKSI       :", status)
    fmt.Println("==========================================")
}
