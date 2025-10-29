package main

import "fmt"

type kubus struct {
	dataSisi int
	luasP int
	volume int 
}

type arrKubus [200]kubus 

var k arrKubus 

func main() {
	
}



func hitungKubus(T *arrKubus) {

	var T arrKubus
	var i, n int
	var totV, totP int
	
	for i = 0; i < n; i++ {
	fmt.Scan(&k.dataSisi)
	if k.dataSisi != 0 {
		T[i] = k.dataSisi
	} else {
		break
	}
	
	totV = 0
	for i = 0; i < n; i++ {
		totV = totV + T[i]
	}


	fmt.Print(totV)



}
}