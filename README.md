# Aplikasi Simulasi Seleksi Penerimaan Karyawan Baru

Program berbasis bahasa pemrograman Go (Golang) untuk mensimulasikan proses seleksi penerimaan karyawan baru menggunakan sistem pembobotan skor pendidikan, pengalaman kerja, dan nilai tes.

## Sistem Pembobotan Nilai
- **Pendidikan (15%):** S2 = 100 | S1 = 85 | D3 = 70 | SMA/SMK = 55 | Lainnya = 0
- **Pengalaman Kerja (15%):** ≥ 5 tahun = 100 | ≥ 3 tahun = 85 | ≥ 1 tahun = 70 | < 1 tahun = 50
- **Tes Tertulis (25%)**
- **Wawancara (20%)**
- **Tes Keterampilan (25%)**

## Kriteria Kelulusan
Calon karyawan dinyatakan **DITERIMA** apabila memenuhi seluruh syarat berikut:
- Nilai Tes Tertulis minimal **60**
- Nilai Wawancara minimal **60**
- Nilai Tes Keterampilan minimal **60**
- Nilai Akhir minimal **75**

## Pseudocode
```text
PROGRAM SeleksiPenerimaanKaryawanBaru

DEKLARASI
    nama, pendidikan, status : string
    pengalaman : integer
    tulis, wawancara, keterampilan : real
    skorPend, skorPeng, nilaiAkhir : real

ALGORITMA
    OUTPUT("APLIKASI SIMULASI SELEKSI PENERIMAAN KARYAWAN BARU")

    OUTPUT("Nama calon karyawan: ")
    INPUT(nama)
    OUTPUT("Pendidikan (SMA/SMK/D3/S1/S2): ")
    INPUT(pendidikan)
    OUTPUT("Pengalaman kerja (tahun): ")
    INPUT(pengalaman)
    OUTPUT("Nilai tes tertulis: ")
    INPUT(tulis)
    OUTPUT("Nilai wawancara: ")
    INPUT(wawancara)
    OUTPUT("Nilai tes keterampilan: ")
    INPUT(keterampilan)

    // Menentukan skor pendidikan
    IF pendidikan = "S2" THEN
        skorPend <- 100
    ELSE IF pendidikan = "S1" THEN
        skorPend <- 85
    ELSE IF pendidikan = "D3" THEN
        skorPend <- 70
    ELSE IF pendidikan = "SMA" OR pendidikan = "SMK" THEN
        skorPend <- 55
    ELSE
        skorPend <- 0
    ENDIF

    // Menentukan skor pengalaman kerja
    IF pengalaman >= 5 THEN
        skorPeng <- 100
    ELSE IF pengalaman >= 3 THEN
        skorPeng <- 85
    ELSE IF pengalaman >= 1 THEN
        skorPeng <- 70
    ELSE
        skorPeng <- 50
    ENDIF

    // Menghitung nilai akhir berdasarkan bobot
    nilaiAkhir <- (skorPend * 0.15) + (skorPeng * 0.15) + (tulis * 0.25) + (wawancara * 0.20) + (keterampilan * 0.25)

    // Menentukan status seleksi
    IF tulis >= 60 AND wawancara >= 60 AND keterampilan >= 60 AND nilaiAkhir >= 75 THEN
        status <- "DITERIMA"
    ELSE
        status <- "TIDAK DITERIMA"
    ENDIF

    // Menampilkan hasil seleksi
    OUTPUT("HASIL SELEKSI CALON KARYAWAN")
    OUTPUT("Nama: ", nama)
    OUTPUT("Pendidikan: ", pendidikan)
    OUTPUT("Pengalaman Kerja: ", pengalaman, " tahun")
    OUTPUT("Skor Pendidikan: ", skorPend)
    OUTPUT("Skor Pengalaman: ", skorPeng)
    OUTPUT("Nilai Tes Tertulis: ", tulis)
    OUTPUT("Nilai Wawancara: ", wawancara)
    OUTPUT("Nilai Keterampilan: ", keterampilan)
    OUTPUT("Nilai Akhir: ", nilaiAkhir)
    OUTPUT("STATUS SELEKSI: ", status)
ENDPROGRAM
```
