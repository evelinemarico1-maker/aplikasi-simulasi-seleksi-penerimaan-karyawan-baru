# Aplikasi Simulasi Seleksi Penerimaan Karyawan Baru

Program sederhana menggunakan bahasa pemrograman Go (Golang) untuk mensimulasikan proses seleksi penerimaan karyawan baru berdasarkan tingkat pendidikan dan nilai tes (tes tertulis, wawancara, dan keterampilan).

## Kriteria Kelulusan
- **Pendidikan:** Minimal S1 (S1, S2, atau S3)
- **Nilai Tes Tertulis:** Minimal 75
- **Nilai Wawancara:** Minimal 75
- **Nilai Tes Keterampilan:** Minimal 75

## Pseudocode
```text
PROGRAM SeleksiPenerimaanKaryawanBaru

DEKLARASI
    nama, pendidikan, pengalaman : string
    tulis, wawancara, keterampilan : integer
    rataRata : real

ALGORITMA
    OUTPUT("SELEKSI PENERIMAAN KARYAWAN BARU")
    INPUT(nama, pendidikan, pengalaman, tulis, wawancara, keterampilan)

    rataRata <- (tulis + wawancara + keterampilan) / 3

    OUTPUT("HASIL SELEKSI")
    OUTPUT(nama, pendidikan, pengalaman, rataRata)

    IF (pendidikan = "S1" OR pendidikan = "S2" OR pendidikan = "S3") AND
       (tulis >= 75 AND wawancara >= 75 AND keterampilan >= 75) THEN
        OUTPUT("Status: DITERIMA")
    ELSE
        OUTPUT("Status: TIDAK DITERIMA")
    ENDIF
ENDPROGRAM
```
