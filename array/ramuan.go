package main

import "fmt"

const NMAX int = 100

type tabT [NMAX]int

func main() {
	var n, i, ramDM, ramM int
	var DM, M, x, y tabT

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&DM[i], &M[i], &x[i], &y[i])
	}

	for i = 0; i < n; i++ {
		ramDM = DM[i] / x[i]
		ramM = M[i] / y[i]
		

	}

	fmt.Printf("total ramuan yang berhasil dibuat dari lemari persediaan %d sebanyak: %d", i+1, ramDM)
	fmt.Printf("total ramuan yang berhasil dibuat dari lemari persediaan %d sebanyak: %d", i+1, ramM)
}
