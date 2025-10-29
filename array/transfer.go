package main

import "fmt"

func main() {
	type transfer struct {
		jenis_trans string
		nama        string
		harga_trans int
	}

	const NMAX int = 256
	type TabTransfer [NMAX]transfer

	var T transfer
	var i, n int
	var jumlahIn, jumlahOut int

	jumlahIn = 0
	jumlahOut = 0
	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&T.jenis_trans, &T.nama, &T.harga_trans)

		if T.jenis_trans == "in" {
			jumlahIn = jumlahIn + T.harga_trans
		}

		if T.jenis_trans == "out" {
			jumlahOut = jumlahOut + T.harga_trans
		}
	}

	if jumlahOut > jumlahIn {
		fmt.Print(true)
	} else {
		fmt.Print(false)
	}

}
