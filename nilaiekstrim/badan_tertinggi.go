package main 

import "fmt"

const NMAX int = 1024
type student struct {
	name string
	age int
	height int
}

func main() {
	type tabStudent [NMAX]student
	var s student

	var i, n int
	for i = 0; i < n; i++ {
		fmt.Scan(&s.name, &s.age, &s.height)
	}

	tallestStudent(s, n)

}

func tallestStudent(S tabStudent, n int) string {

	var max int
	if S.age == 18 {
		max = S[0]
		for i := 1; i < n; i++ {
			if max < S[i] {
				max = S[i]
			}
		}
	}
	return max
}