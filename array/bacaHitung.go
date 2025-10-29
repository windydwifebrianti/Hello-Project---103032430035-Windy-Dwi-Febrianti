package main

import "fmt"

const NMAX int = 256

type TabInt [NMAX]int

func main() {
	var t TabInt
	var n int
	bacaData(&t, &n)
	fmt.Println(rataRata(t, n))

}

func bacaData(T *TabInt, n *int) {
	var bil int
	fmt.Scan(&bil)
	*n = 0
	for *n < NMAX && bil != -1 {
		T[*n] = bil
		*n++
		fmt.Scan(&bil)
	}
}

func rataRata(T TabInt, n int) float64 {
	var rata float64
	var jumlah, i int

	jumlah = 0
	for i = 0; i <= n-1; i++ {
		jumlah = jumlah + T[i]
	}
	rata = float64(jumlah) / float64(n)
	return rata
}
