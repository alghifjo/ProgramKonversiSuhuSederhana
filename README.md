# Konversi Suhu Sederhana
Program Konversi Suhu Sederhana berbasis antarmuka teks (Command Line Interface) yang dibuat menggunakan Bahasa Golang(GO). 
Untuk membantu mengkonversikan suhu dengan sederhana.

## Anggota
- Muhammad Rifqi Alghifari - 110022600114
- Sahala Sitanggang - 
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
| `otalCelsius, rataCelsius, minCelsius, maxCelsius` | float64 |	Statistik suhu (total, rata-rata, terendah, tertinggi) di Menu 2 dalam Celsius. |
| `skala` |	string | Skala suhu asal (C, F, K, atau R). |
| `ulang` |	string | Konfirmasi kembali ke menu (y atau n). |
| `kondisi` | string | Klasifikasi suhu (misalnya Dingin, Panas). |
| `pesan` |	string | Teks prompt untuk input angka float. |
| `ch`| byte | Karakter sementara saat membersihkan buffer input. |

## Flowchart
![Flowchart Konversi Suhu](docs/Flowchart.png)

## Pseudocode

## Cara Menjalankan Program
