package main

import (
	"fmt"
	"strconv"
)

func main() {

	var angkaPertama = "8"
	var angkaKedua = "5"
	var angkaKetiga = "6"
	var angkaKeempat = "7"

	var num1, err1 = strconv.Atoi(angkaPertama)

	if err1 == nil {
		fmt.Println(num1)
	}

	var num2, err2 = strconv.Atoi(angkaKedua)

	if err2 == nil {
		fmt.Println(num2)
	}

	var num3, err3 = strconv.Atoi(angkaKetiga)

	if err3 == nil {
		fmt.Println(num3)
	}

	var num4, err4 = strconv.Atoi(angkaKeempat)

	if err4 == nil {
		fmt.Println(num4)
	}

	var sum int
	sum = num1 + num2 + num3 + num4
	fmt.Println("Hasil penjumlahannya adalah: ",sum)
}
