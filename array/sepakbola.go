package main

import "fmt"

const NMAX int = 10

type tim struct {
	gol                                              [NMAX]int
	totPertandingan, totGol, totKebobolan, totMenang int
	totKalah, totDraw, totPoint                      int
}

var timA, timB tim
var nama string
var i, n int

func main() {
	bacaHasil(&timA, &timB)
	cetakHasil(timA, "Tim A")
	cetakHasil(timB, "Tim B")
}

func bacaHasil(tA, tB *tim) {
	for i = 0; i < n; i++ {
		fmt.Scan(&tA.gol[i], &tB.gol[i])
		if tA.gol[i] == -tA.gol[i] && tB.gol[i] == -tB.gol[i] {
			break
		}
	}

	tA.totPertandingan = 0
	for i = 0; i < n; i++ {
		if tA.gol[i] != 0 {
			tA.totPertandingan++
		}
	}

	tA.totPertandingan = 0
	for i = 0; i < n; i++ {
		if tB.gol[i] != 0 {
			tB.totPertandingan++
		}
	}

	tA.totMenang = 0
	for i = 0; i < n; i++ {
		if tA.gol[i] > tB.gol[i] {
			tA.totMenang++
		}
	}

	tB.totMenang = 0
	for i = 0; i < n; i++ {
		if tB.gol[i] > tA.gol[i] {
			tB.totMenang++
		}
	}

	tA.totKalah = 0
	for i = 0; i < n; i++ {
		if tA.gol[i] < tB.gol[i] {
			tA.totKalah++
		}
	}

	tB.totKalah = 0
	for i = 0; i < n; i++ {
		if tB.gol[i] < tA.gol[i] {
			tB.totKalah++
		}
	}

	tA.totDraw = 0
	for i = 0; i < n; i++ {
		if tA.gol[i] == tB.gol[i] {
			tA.totDraw++
		}
	}

	tB.totDraw = 0
	for i = 0; i < n; i++ {
		if tB.gol[i] == tA.gol[i] {
			tB.totDraw++
		}
	}

	tA.totGol = 0
	for i = 0; i < n; i++ {
		tA.totGol = tA.gol[i] + tA.totGol
	}

	tB.totGol = 0
	for i = 0; i < n; i++ {
		tB.totGol = tB.gol[i] + tB.totGol
	}

	tA.totPoint = 3*tA.totMenang + 1*tA.totDraw
	tB.totPoint = 3*tB.totMenang + 1*tB.totDraw

}

func cetakHasil(t tim, nama string) {
	fmt.Printf("Statistik %s\n", nama)
	fmt.Printf("Total pertandingan: %d\n", t.totPertandingan)
	fmt.Printf("Gol tiap pertandingan:")
	for i := 0; i < t.totPertandingan; i++ {
		fmt.Printf(" %d", t.gol[i])
	}
	fmt.Println()
	fmt.Printf("Total menang: %d\n", t.totMenang)
	fmt.Printf("Total draw: %d\n", t.totDraw)
	fmt.Printf("Total kalah: %d\n", t.totKalah)
	fmt.Printf("Total gol: %d\n", t.totGol)
	fmt.Printf("Total kebobolan: %d\n", t.totKebobolan)
	fmt.Printf("Total point: %d\n", t.totPoint)
	fmt.Println()
}
