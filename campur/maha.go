package main

import "fmt"

type mahasiswa struct {
	nama, nim string
	nilai float64
} 
const NMAX = 1000 
type tabMahasiswa [NMAX]mahasiswa 

func baca(A *tabMahasiswa, n *int) {
	if A[*n].nama != "none" && A[*n].nim != "none" && A[*n].nilai != 0.0 {
		fmt.Scan(&A[*n].nama, &A[*n].nim, &A[*n].nilai)
	} else {
		break
	}
}

func cetak(A tabMahasiswa, n int) {
	for A[n].nama != "none" && A[n].nim != "none" && A[n].nilai != 0.0 {
		fmt.Print(A[n].nama, A[n].nim, A[n].nilai)
	}
}

func mhsNilaiTertinggi(A tabMahasiswa, n int) string {
	var max int

	max = 0
	for i := 0; i < n; i++ {
		if A[i].nilai > A[max] {
		max = n
	}
	}
	fmt.Print()
}

func main () {
	
}

