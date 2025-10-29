package main

import "fmt"

const NMAX int = 20

type tabInt [NMAX]int

func main() {
	var data tabInt
	var banyakData int

	baca(&data, &banyakData)
	cetakElemen(data, banyakData)
	cetakInfo(data, banyakData)
}

func baca(A *tabInt, n *int) {
	var input int
	*n = 0
	for *n < NMAX {
		fmt.Scan(&input)

		if input <= 0 {
			break
		}

		(*A)[*n] = input
		*n = *n + 1
	}
}

func cetakElemen(A tabInt, n int) {
	fmt.Print("Elemen array: ")
	for i := 0; i < n; i++ {
		fmt.Printf("%d ", A[i])

	}
	fmt.Println()
}

func maksimum(A tabInt, n int) int {

	maks := A[0]
	k := 1

	for k < n {
		if maks < A[k] {
			maks = A[k]
		}
		k = k + 1
	}
	return maks
}

func minimum(A tabInt, n int) int {
	min := A[0]
	k := 1

	for k < n {
		if min > A[k] {
			min = A[k]
		}
		k = k + 1
	}
	return min
}

func cetakInfo(A tabInt, n int) {
	maks := maksimum(A, n)
	min := minimum(A, n)
	fmt.Println("Nilai maksimum : ", maks)
	fmt.Println("Nilai minimum : ", min)
	fmt.Println("Banyak elemen : ", n)
}
