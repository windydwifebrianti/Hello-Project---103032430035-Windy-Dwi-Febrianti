package main

import (
	"fmt"
	"strings"
	"strconv"

)

func main () {

	kalimat := "halo halo bandung"
	angka := 2021
	find := "halo halo"
	ReplaceWith := "Hi Hi"

	str := strconv.Itoa(angka)

	var newText1 = strings.Replace(kalimat, find, ReplaceWith,-1)
	var newText2 = "\"" + newText1 + "\"" +" - " + str

	fmt.Println(newText2)

}