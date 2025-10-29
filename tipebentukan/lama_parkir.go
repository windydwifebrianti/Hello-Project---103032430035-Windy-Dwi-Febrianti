package main

import "fmt"

type waktu struct {
	jam, menit, detik int
}

func main() {

	var total int
	var T waktu

	var wMasuk, wKeluar waktu
	fmt.Scan(&wMasuk.jam, &wMasuk.menit, &wMasuk.detik)
	fmt.Scan(&wKeluar.jam, &wKeluar.menit, &wKeluar.detik)

	total = (wKeluar.jam - wMasuk.jam)*3600 + 
	(wKeluar.menit - wMasuk.menit)*60 +
	(wKeluar.detik - wMasuk.detik)

	T.jam = total/3600
	T.menit = (total % 3600) / 60
	T.detik = (total % 3600) % 60

	fmt.Print(T.jam, T.menit, T.detik)

}