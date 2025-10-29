package main

import (
	"fmt"
	"math"
)

type titik struct {
	x, y float64
}

func main() {

	var dAB, dAC float64
	var tA, tB, tC titik
	fmt.Scan(&tA.x, &tA.y)
	fmt.Scan(&tB.x, &tB.y)
	fmt.Scan(&tC.x, &tC.y)

	dAB = math.Sqrt(math.Pow((tA.x - tB.x),2) + math.Pow((tA.y - tB.y),2))
	dAC = math.Sqrt(math.Pow((tC.x - tA.x),2) + math.Pow((tC.y - tA.y),2))

	fmt.Println(dAC <= dAB)
}