package main

import "fmt"

const NMAX int = 256

type tabInt [NMAX]int

func main() {
	var N int
	var arr tabInt

	fmt.Scan(&N)
	isiArray(&arr, N)
	prosesAngkaGanjil(arr, N)
}

func isiArray(arrInt *tabInt, n int) {
	var input, i int
	for i = 0; i < n; i++ {
		fmt.Scan(&input)
		for i = 0; i < n; i++ {
			if input > 0 {
				arrInt[i] = input
			} else {
				fmt.Scan(&input)
			}
		}
	}
}

func cekGanjil(x int) bool {

}

func prosesAngkaGanjil(arrInt tabInt, n int) {
	
}