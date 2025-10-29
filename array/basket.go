package main

import "fmt"

const NMAX int = 1000
type tabStr [NMAX]int
type tabInt [NMAX]int

func main() {
	var n, i, totalP int
	var rata2 float64
	var FT, TW, TH, total tabInt

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&nm[i], &FT[i], &TW[i], &TH[i])
	}

	for i = 0; i < n; i++ {
		total[i] = FT[i] + TW[i] + TH[i]
	}

	totalP = 0
	for i = 0; i < n; i++ {
		totalP = totalP + total[i]
	}

	rata2 = float64(totalP) / float64(n)

	fmt.Printf("Poin yang diperoleh %s adalah %d", )
}
