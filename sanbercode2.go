//soal 2
package main

import (
	"fmt"
	"strings"
)

func main() {

halo := "Halo Dunia"
find := "Dunia"
var replaceWith = "Golang"

var newText1 = strings.Replace(halo, find, replaceWith, 1)
fmt.Println(newText1)

}