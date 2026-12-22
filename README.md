# Konversi Suhu Sederhana
Program Konversi Suhu Sederhana berbasis antarmuka teks (Command Line Interface) yang dibuat menggunakan Bahasa Golang(GO). 
Untuk membantu mengkonversikan suhu dengan sederhana.

## Anggota
- Muhammad Rifqi Alghifari - 110022600114
- Sahala Sitanggang - 110022600004
- Alfatar Maynaufal Musa - 110022600154

## Deskripsi

Program ini dapat mengonversi satu nilai suhu dari salah satu skala asal (Celsius, Fahrenheit, Kelvin, atau Reamur) ke seluruh skala lainnya secara otomatis dengan ketelitian dua angka di belakang koma, serta mengonversi sejumlah n data suhu sekaligus beserta statistiknya (rata-rata, suhu terendah, dan tertinggi). Program juga menampilkan klasifikasi kondisi suhu (Beku hingga Mendidih) dan mencatat total konversi yang dilakukan.

## Fitur & Penanganan Error

- **Konversi Tunggal:** Input 1 suhu dari skala asal (C, F, K, R), output otomatis ke 3 skala lainnya (2 desimal).
- **Konversi Banyak Data & Statistik:** Input n data suhu, tampilkan hasil konversi, rata-rata, suhu terendah (min), dan tertinggi (max) dalam acuan Celsius beserta konversi rata-ratanya.
- **Klasifikasi Kondisi Suhu:** Menampilkan label otomatis berdasarkan suhu Celsius (Beku, Dingin, Sejuk/Normal, Hangat, Panas, Mendidih).
- **Penghitung Total Konversi:** Menghitung berapa kali konversi dilakukan selama aplikasi berjalan hingga user memilih keluar.
- **Input bukan angka:** Tampilkan pesan error dan minta input ulang tanpa menghentikan program.
- **Pilihan menu / skala tidak valid:** Validasi agar hanya menerima opsi yang tersedia (misal: 1–4 atau C/F/K/R).
- **Nilai di bawah nol mutlak:** Tolak suhu di bawah -273.15 °C (0 K, -459.67 °F, -218.52 °R) karena tidak valid secara fisika.
- **Jumlah data n tidak valid:** Tolak nilai n ≤ 0 atau bukan bilangan bulat pada fitur konversi banyak data.
- **Penghitung tidak bertambah saat error:** Total konversi hanya dihitung untuk input yang berhasil diproses.

## Kamus Data
| Nama Variabel | Tipe Data | Keterangan / Fungsi dalam Program |
|---|---|---|
| `berjalan` | bool | Status aktif loop utama program. |
| `menuValid, valid, suhuValid, jumlahValid, ulangValid` | bool | Flag status validitas input (menu, baca input, suhu, jumlah data, dan ulang). |
| `menu` | int | Pilihan menu utama (1, 2, atau 3). |
| `jumlahData` | int | Banyaknya data suhu di Menu 2 (minimal 1). |
| `i` | int | Pencacah iterasi loop data suhu di Menu 2. |
| `totalKonversi` |	int | Total konversi suhu yang berhasil dilakukan. |
| `suhuAwal, suhu, nilai` | float64 | Nilai suhu input/parameter/sementara sebelum diproses. |
| `celsius, fahrenheit, kelvin, reamur` |	float64 |	Hasil konversi suhu ke empat skala utama. |
| `totalCelsius, rataCelsius, minCelsius, maxCelsius` | float64 |	Statistik suhu (total, rata-rata, terendah, tertinggi) di Menu 2 dalam Celsius. |
| `skala` |	string | Skala suhu asal (C, F, K, atau R). |
| `ulang` |	string | Konfirmasi kembali ke menu (y atau n). |
| `kondisi` | string | Klasifikasi suhu (misalnya Dingin, Panas). |
| `pesan` |	string | Teks prompt untuk input angka float. |

## Flowchart
![Flowchart Konversi Suhu](flowchart_konversi.jpeg)

## Penjelasan Alur Flowchart
- **Menu 1 (Tunggal):** Input skala (C/F/K/R) → validasi skala → input nilai suhu → validasi angka & batas nol mutlak → konversi ke C/F/K/R + klasifikasi → cetak hasil & tambah totalKonversi.
- **Menu 2 (Banyak Data):** Input jumlahData (minimal 1) → ulangi proses konversi & validasi tiap data sambil memperbarui total, min, max, dan totalKonversi → hitung rata-rata & cetak statistik.
- **Menu 3 (Keluar):** Cetak totalKonversi → SELESAI.

## Pseudocode

```text
Program KonversiSuhuSederhana
kamus
    berjalan, menuValid, valid, suhuValid, jumlahValid, ulangValid: boolean
    menu, jumlahData, i, totalKonversi: integer
    suhuAwal, celsius, fahrenheit, kelvin, reamur: real
    totalCelsius, rataCelsius, minCelsius, maxCelsius: real
    skala, ulang, kondisi: string

algoritma
    berjalan <- true
    totalKonversi <- 0

    output("=== APLIKASI KONVERSI SUHU SEDERHANA ===")

    while berjalan == true do
        output("MENU UTAMA:")
        output("1. Konversi Suhu Tunggal (C, F, K, R)")
        output("2. Konversi Banyak Suhu & Statistik Rata-Rata")
        output("3. Keluar")

        menuValid <- false
        while menuValid == false do
            output("Pilih menu (1-3): ")
            input(menu)
            if input bukan integer then
                output("Error: Pilihan menu harus berupa angka 1, 2, atau 3.")
            else if menu < 1 or menu > 3 then
                output("Error: Menu tidak tersedia! Silakan pilih 1, 2, atau 3.")
            else
                menuValid <- true
            endif
        endwhile

        if menu == 1 then
            // Validasi input skala asal
            valid <- false
            while valid == false do
                output("Pilih skala asal (C, F, K, R): ")
                input(skala)
                if skala == "C" or skala == "c" then
                    skala <- "C"
                    valid <- true
                else if skala == "F" or skala == "f" then
                    skala <- "F"
                    valid <- true
                else if skala == "K" or skala == "k" then
                    skala <- "K"
                    valid <- true
                else if skala == "R" or skala == "r" then
                    skala <- "R"
                    valid <- true
                else
                    output("Error: Skala tidak valid! Hanya boleh memilih C, F, K, atau R.")
                endif
            endwhile

            // Validasi nilai suhu & batas nol mutlak
            suhuValid <- false
            while suhuValid == false do
                output("Masukkan nilai suhu: ")
                input(suhuAwal)
                if input bukan real then
                    output("Error: Input harus berupa angka.")
                else if (skala == "C" and suhuAwal < -273.15) or
                        (skala == "F" and suhuAwal < -459.67) or
                        (skala == "K" and suhuAwal < 0) or
                        (skala == "R" and suhuAwal < -218.52) then
                    output("Error: Suhu di bawah batas nol mutlak.")
                else
                    suhuValid <- true
                endif
            endwhile

            // Konversi ke Celsius lalu ke semua skala
            if skala == "C" then
                celsius <- suhuAwal
            else if skala == "F" then
                celsius <- (suhuAwal - 32.0) * 5.0 / 9.0
            else if skala == "K" then
                celsius <- suhuAwal - 273.15
            else
                celsius <- suhuAwal * 5.0 / 4.0
            endif

            fahrenheit <- (celsius * 9.0 / 5.0) + 32.0
            kelvin <- celsius + 273.15
            reamur <- celsius * 4.0 / 5.0

            // Klasifikasi kondisi suhu
            if celsius < 0 then
                kondisi <- "Beku (Di bawah titik beku air)"
            else if celsius < 15 then
                kondisi <- "Dingin"
            else if celsius < 25 then
                kondisi <- "Sejuk / Normal"
            else if celsius < 35 then
                kondisi <- "Hangat"
            else if celsius < 100 then
                kondisi <- "Panas"
            else
                kondisi <- "Mendidih (Di atas titik didih air)"
            endif

            output("Celsius: ", celsius)
            output("Fahrenheit: ", fahrenheit)
            output("Kelvin: ", kelvin)
            output("Reamur: ", reamur)
            output("Kondisi: ", kondisi)
            totalKonversi <- totalKonversi + 1

        else if menu == 2 then
            jumlahValid <- false
            while jumlahValid == false do
                output("Masukkan jumlah data suhu yang akan dikonversi (minimal 1): ")
                input(jumlahData)
                if input bukan integer then
                    output("Error: Jumlah data harus berupa bilangan bulat.")
                else if jumlahData < 1 then
                    output("Error: Jumlah data minimal adalah 1.")
                else
                    jumlahValid <- true
                endif
            endwhile

            totalCelsius <- 0
            minCelsius <- 0
            maxCelsius <- 0

            i <- 1
            while i <= jumlahData do
                output("Data Suhu ke-", i)

                valid <- false
                while valid == false do
                    output("Pilih skala asal (C, F, K, R): ")
                    input(skala)
                    if skala == "C" or skala == "c" then
                        skala <- "C"
                        valid <- true
                    else if skala == "F" or skala == "f" then
                        skala <- "F"
                        valid <- true
                    else if skala == "K" or skala == "k" then
                        skala <- "K"
                        valid <- true
                    else if skala == "R" or skala == "r" then
                        skala <- "R"
                        valid <- true
                    else
                        output("Error: Skala tidak valid! Hanya boleh memilih C, F, K, atau R.")
                    endif
                endwhile

                suhuValid <- false
                while suhuValid == false do
                    output("Masukkan nilai suhu: ")
                    input(suhuAwal)
                    if input bukan real then
                        output("Error: Input harus berupa angka.")
                    else if (skala == "C" and suhuAwal < -273.15) or
                            (skala == "F" and suhuAwal < -459.67) or
                            (skala == "K" and suhuAwal < 0) or
                            (skala == "R" and suhuAwal < -218.52) then
                        output("Error: Suhu di bawah batas nol mutlak.")
                    else
                        suhuValid <- true
                    endif
                endwhile

                if skala == "C" then
                    celsius <- suhuAwal
                else if skala == "F" then
                    celsius <- (suhuAwal - 32.0) * 5.0 / 9.0
                else if skala == "K" then
                    celsius <- suhuAwal - 273.15
                else
                    celsius <- suhuAwal * 5.0 / 4.0
                endif

                fahrenheit <- (celsius * 9.0 / 5.0) + 32.0
                kelvin <- celsius + 273.15
                reamur <- celsius * 4.0 / 5.0

                if celsius < 0 then
                    kondisi <- "Beku (Di bawah titik beku air)"
                else if celsius < 15 then
                    kondisi <- "Dingin"
                else if celsius < 25 then
                    kondisi <- "Sejuk / Normal"
                else if celsius < 35 then
                    kondisi <- "Hangat"
                else if celsius < 100 then
                    kondisi <- "Panas"
                else
                    kondisi <- "Mendidih (Di atas titik didih air)"
                endif

                output("Celsius: ", celsius)
                output("Fahrenheit: ", fahrenheit)
                output("Kelvin: ", kelvin)
                output("Reamur: ", reamur)
                output("Kondisi: ", kondisi)

                totalCelsius <- totalCelsius + celsius
                if i == 1 then
                    minCelsius <- celsius
                    maxCelsius <- celsius
                else
                    if celsius < minCelsius then
                        minCelsius <- celsius
                    endif
                    if celsius > maxCelsius then
                        maxCelsius <- celsius
                    endif
                endif

                totalKonversi <- totalKonversi + 1
                i <- i + 1
            endwhile

            rataCelsius <- totalCelsius / jumlahData
            output("Jumlah Data: ", jumlahData)
            output("Rata-rata Suhu (C): ", rataCelsius)
            output("Suhu Terendah (C): ", minCelsius)
            output("Suhu Tertinggi (C): ", maxCelsius)

        else if menu == 3 then
            berjalan <- false
        endif

        if berjalan == true then
            ulangValid <- false
            while ulangValid == false do
                output("Kembali ke menu utama? (y/n): ")
                input(ulang)
                if ulang == "y" or ulang == "Y" then
                    ulangValid <- true
                else if ulang == "n" or ulang == "N" then
                    ulangValid <- true
                    berjalan <- false
                else
                    output("Error: Pilihan tidak valid! Ketik 'y' atau 'n'.")
                endif
            endwhile
        endif
    endwhile

    output("Terima kasih! Total konversi: ", totalKonversi)
    output("Program selesai.")
endwhile
endprogram

```
## Tampilan menu
```text
=============================================
     APLIKASI KONVERSI SUHU SEDERHANA        
=============================================
MENU UTAMA:
1. Konversi Suhu Tunggal (C, F, K, R)
2. Konversi Banyak Suhu & Statistik Rata-Rata
3. Keluar
Pilih menu (1-3):
```

## Cara Menjalankan Program

**1. Clone Repository**

```bash
git clone https://github.com/alghifjo/ProgramKonversiSuhuSederhana.git
```

**2. Masuk ke Folder Project**

```bash
cd ProgramKonversiSuhuSederhana
```

**3. Jalankan Program**

```bash
go run main.go
```
