package main

import "fmt"

func main() {
	var kalah int

	for i := 0; i < 5; i++ {
		var hasil string

		fmt.Scan(&hasil)

		if hasil == "kalah" {
			kalah++
		}
		if kalah == 5 {
			fmt.Println("Dipecat")
			return
		}
	}

	fmt.Println("Tidak dipecat")
}
