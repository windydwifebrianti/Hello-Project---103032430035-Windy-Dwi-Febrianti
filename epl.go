package main

import "fmt"

func main() {
	var hasil string
	var kalahBeruntun int

	for i := 0; i < 5; i++ {
		for {
			fmt.Println("Masukkan hasil pertandingan Anda (menang/draw/kalah):")
			fmt.Scan(&hasil)

			// Validasi input
			if hasil == "menang" || hasil == "draw" || hasil == "kalah" {
				break // Keluar dari loop validasi jika input valid
			}

			fmt.Println("Input tidak valid. Harap masukkan 'menang', 'draw', atau 'kalah'.")
		}

		// Logika utama
		if hasil == "kalah" {
			kalahBeruntun++
			if kalahBeruntun == 5 {
				fmt.Println("dipecat")
				return
			}
		} else {
			kalahBeruntun = 0 // Reset kekalahan beruntun jika hasilnya bukan "kalah"
		}
	}

	fmt.Println("tidak dipecat")
}
