package main

import "fmt"

type semangkokMie struct {
	tipeMie string
	rasa    bool
	topping string
}

var mie semangkokMie

func main() {
	var i, hargaTipe, hargaTopping, hargaRasa, total int
	fmt.Scan(&mie.tipeMie, &mie.rasa)

	if mie.tipeMie == "kwetiau" {
		hargaTipe = 8000
	} else if mie.tipeMie == "bihun" {
		hargaTipe = 7000
	} else {
		hargaTipe = 9000
	}

	if mie.rasa == true {
		hargaRasa = 1000
	} else {
		hargaRasa = 0
	}

	for i = 0; i < 5; i++ {
		fmt.Scan(&mie.topping)
		if mie.topping == "0" {
			break
		}

		if mie.topping == "ayam" {
			hargaTopping = hargaTopping + 5000
		} else if mie.topping == "telur" {
			hargaTopping = hargaTopping + 3000
		} else if mie.topping == "sayur" {
			hargaTopping = hargaTopping + 3000
		} else if mie.topping == "pangsit" {
			hargaTopping = hargaTopping + 5000
		}

	}

	total = hargaTipe + hargaTopping + hargaRasa
	fmt.Print(total)
}
