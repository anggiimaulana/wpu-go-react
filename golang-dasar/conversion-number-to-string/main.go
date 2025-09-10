package main

import (
	"fmt"
	"strconv"
)

func main() {
	var nilai int = 99
	var text string = strconv.Itoa(nilai)

	fmt.Println("Nilai ujian: ", text)
}