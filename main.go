package main

import "fmt"

func bersihkanBuffer() {
	var ch byte
	for {
		_, err := fmt.Scanf("%c", &ch)
		if err != nil || ch == '\n' {
			break
		}
	}
}

func bacaAngkaFloat(pesan string) float64 {
	var nilai float64
	var valid bool = false

	for !valid {
		fmt.Print(pesan)
		_, err := fmt.Scanln(&nilai)
		if err != nil {
			fmt.Println("Error: Input harus berupa angka (contoh: 25 atau 36.5). Silakan coba lagi.")
			if err.Error() != "unexpected newline" {
				bersihkanBuffer()
			}
		} else {
			valid = true
		}
	}
	return nilai
}

func bacaSkala() string {
	var skala string
	var valid bool = false

	for !valid {
		fmt.Print("Pilih skala asal (C = Celsius, F = Fahrenheit, K = Kelvin, R = Reamur): ")
		_, err := fmt.Scanln(&skala)
		if err != nil {
			fmt.Println("Error: Input tidak valid. Masukkan satu huruf skala (C, F, K, atau R).")
			if err.Error() != "unexpected newline" {
				bersihkanBuffer()
			}
			continue
		}

		switch skala {
		case "C", "c":
			skala = "C"
			valid = true
		case "F", "f":
			skala = "F"
			valid = true
		case "K", "k":
			skala = "K"
			valid = true
		case "R", "r":
			skala = "R"
			valid = true
		default:
			fmt.Println("Error: Skala tidak valid! Hanya boleh memilih C, F, K, atau R.")
		}
	}
	return skala
}

func validasiNolMutlak(skala string, suhu float64) bool {
	if skala == "C" && suhu < -273.15 {
		fmt.Println("Error: Suhu Celsius tidak boleh kurang dari -273.15 °C (nol mutlak).")
		return false
	} else if skala == "F" && suhu < -459.67 {
		fmt.Println("Error: Suhu Fahrenheit tidak boleh kurang dari -459.67 °F (nol mutlak).")
		return false
	} else if skala == "K" && suhu < 0 {
		fmt.Println("Error: Suhu Kelvin tidak boleh kurang dari 0 K (nol mutlak).")
		return false
	} else if skala == "R" && suhu < -218.52 {
		fmt.Println("Error: Suhu Reamur tidak boleh kurang dari -218.52 °R (nol mutlak).")
		return false
	}
	return true
}

func konversiKeCelsius(skala string, suhu float64) float64 {
	var celsius float64
	switch skala {
	case "C":
		celsius = suhu
	case "F":
		celsius = (suhu - 32.0) * 5.0 / 9.0
	case "K":
		celsius = suhu - 273.15
	case "R":
		celsius = suhu * 5.0 / 4.0
	}
	return celsius
}

func klasifikasiSuhu(celsius float64) string {
	if celsius < 0 {
		return "Beku (Di bawah titik beku air)"
	} else if celsius < 15 {
		return "Dingin"
	} else if celsius < 25 {
		return "Sejuk / Normal"
	} else if celsius < 35 {
		return "Hangat"
	} else if celsius < 100 {
		return "Panas"
	} else {
		return "Mendidih (Di atas titik didih air)"
	}
}

func tampilkanHasilKonversi(celsius float64) {
	var fahrenheit float64 = (celsius * 9.0 / 5.0) + 32.0
	var kelvin float64 = celsius + 273.15
	var reamur float64 = celsius * 4.0 / 5.0
	var kondisi string = klasifikasiSuhu(celsius)

	fmt.Println("---------------------------------------------")
	fmt.Println("HASIL KONVERSI SUHU:")
	fmt.Printf("  Celsius    : %.2f °C\n", celsius)
	fmt.Printf("  Fahrenheit : %.2f °F\n", fahrenheit)
	fmt.Printf("  Kelvin     : %.2f K\n", kelvin)
	fmt.Printf("  Reamur     : %.2f °R\n", reamur)
	fmt.Printf("  Kondisi    : %s\n", kondisi)
	fmt.Println("---------------------------------------------")
}

func main() {
	var berjalan bool = true
	var totalKonversi int = 0

	fmt.Println("=============================================")
	fmt.Println("     APLIKASI KONVERSI SUHU SEDERHANA        ")
	fmt.Println("=============================================")

	for berjalan {
		fmt.Println("MENU UTAMA:")
		fmt.Println("1. Konversi Suhu Tunggal (C, F, K, R)")
		fmt.Println("2. Konversi Banyak Suhu & Statistik Rata-Rata")
		fmt.Println("3. Keluar")

		var menu int
		var menuValid bool = false

		for !menuValid {
			fmt.Print("Pilih menu (1-3): ")
			_, err := fmt.Scanln(&menu)
			if err != nil {
				fmt.Println("Error: Pilihan menu harus berupa angka 1, 2, atau 3.")
				if err.Error() != "unexpected newline" {
					bersihkanBuffer()
				}
			} else if menu < 1 || menu > 3 {
				fmt.Println("Error: Menu tidak tersedia! Silakan pilih 1, 2, atau 3.")
			} else {
				menuValid = true
			}
		}

		switch menu {
		case 1:
			var skala string = bacaSkala()
			var suhuAwal float64
			var suhuValid bool = false

			for !suhuValid {
				suhuAwal = bacaAngkaFloat("Masukkan nilai suhu: ")
				suhuValid = validasiNolMutlak(skala, suhuAwal)
			}

			var celsius float64 = konversiKeCelsius(skala, suhuAwal)
			tampilkanHasilKonversi(celsius)
			totalKonversi = totalKonversi + 1

		case 2:
			var jumlahData int
			var jumlahValid bool = false

			for !jumlahValid {
				fmt.Print("Masukkan jumlah data suhu yang akan dikonversi (minimal 1): ")
				_, err := fmt.Scanln(&jumlahData)
				if err != nil {
					fmt.Println("Error: Jumlah data harus berupa bilangan bulat.")
					if err.Error() != "unexpected newline" {
						bersihkanBuffer()
					}
				} else if jumlahData < 1 {
					fmt.Println("Error: Jumlah data minimal adalah 1.")
				} else {
					jumlahValid = true
				}
			}

			var totalCelsius float64 = 0
			var minCelsius float64 = 0
			var maxCelsius float64 = 0

			for i := 1; i <= jumlahData; i++ {
				fmt.Printf("\n--- Data Suhu ke-%d ---\n", i)
				var skala string = bacaSkala()
				var suhuAwal float64
				var suhuValid bool = false

				for !suhuValid {
					suhuAwal = bacaAngkaFloat("Masukkan nilai suhu: ")
					suhuValid = validasiNolMutlak(skala, suhuAwal)
				}

				var celsius float64 = konversiKeCelsius(skala, suhuAwal)
				tampilkanHasilKonversi(celsius)

				totalCelsius = totalCelsius + celsius
				if i == 1 {
					minCelsius = celsius
					maxCelsius = celsius
				} else {
					if celsius < minCelsius {
						minCelsius = celsius
					}
					if celsius > maxCelsius {
						maxCelsius = celsius
					}
				}
				totalKonversi = totalKonversi + 1
			}

			var rataCelsius float64 = totalCelsius / float64(jumlahData)
			fmt.Println("\n=============================================")
			fmt.Println("STATISTIK KESELURUHAN (dalam Celsius):")
			fmt.Printf("  Jumlah Data    : %d\n", jumlahData)
			fmt.Printf("  Rata-rata Suhu : %.2f °C (%.2f °F | %.2f K | %.2f °R)\n",
				rataCelsius, (rataCelsius*9.0/5.0)+32.0, rataCelsius+273.15, rataCelsius*4.0/5.0)
			fmt.Printf("  Suhu Terendah  : %.2f °C\n", minCelsius)
			fmt.Printf("  Suhu Tertinggi : %.2f °C\n", maxCelsius)
			fmt.Println("=============================================")

		case 3:
			berjalan = false
		}

		if berjalan {
			var ulang string
			var ulangValid bool = false
			for !ulangValid {
				fmt.Print("\nKembali ke menu utama? (y/n): ")
				_, err := fmt.Scanln(&ulang)
				if err != nil {
					fmt.Println("Error: Masukkan 'y' untuk ya atau 'n' untuk tidak.")
					if err.Error() != "unexpected newline" {
						bersihkanBuffer()
					}
				} else if ulang == "y" || ulang == "Y" {
					ulangValid = true
				} else if ulang == "n" || ulang == "N" {
					ulangValid = true
					berjalan = false
				} else {
					fmt.Println("Error: Pilihan tidak valid! Ketik 'y' atau 'n'.")
				}
			}
		}
	}

	fmt.Printf("\nTerima kasih! Total konversi yang telah dilakukan: %d kali.\n", totalKonversi)
	fmt.Println("Program selesai.")
}
