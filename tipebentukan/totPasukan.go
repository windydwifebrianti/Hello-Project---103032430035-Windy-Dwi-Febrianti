package main

import "fmt"

type data_pasukan struct {
	nama     string
	artileri int
	kavaleri int
}

func main() {
	var p1, p2, p3 data_pasukan

	fmt.Scan(&p1.nama, &p1.artileri, &p1.kavaleri)
	fmt.Scan(&p2.nama, &p2.artileri, &p2.kavaleri)
	fmt.Scan(&p3.nama, &p3.artileri, &p3.kavaleri)

	fmt.Print(jumlah(p1, p2, p3))

}

func jumlah(A, B, C data_pasukan) int {
	var total int
	total = A.artileri + B.artileri + C.artileri +
		A.kavaleri + B.kavaleri + C.kavaleri

	return total
}
