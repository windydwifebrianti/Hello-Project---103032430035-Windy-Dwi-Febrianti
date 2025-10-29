package main

import "fmt"

const NMAX int = 256

type tabInt [NMAX]int

func main() {
	var t tabInt
	var i, n int

	fmt.Scan(&n)
	for i = 0; i < n; i++ {
		fmt.Scan(&t[i])
	}

	cariNilaiTengah(t, n)

}

func cariNilaiTengah(T tabInt, n int) {

	if n%2 != 0 {
		fmt.Println(T[n/2])
	} else {
		median := (T[n/2] + T[(n/2)-1]) / 2
		fmt.Println(median)
	}

}
