package main

import "fmt"

func main() {
	number := [5]int{100, 88, 90, 91, 85}
	fmt.Println("Jumlah elemen dalam array: ", len(number))
	fmt.Println("Index ke-1: ", number[1])
	number[1] = 99
	fmt.Println("Index ke-1: ", number[1])

	fmt.Println("Ini adalah array: ")
	
	for index, value := range number {
		fmt.Println("isi index ke: ", index, " = ", value)
	}

	arr1 := [3]int{390, 500, 600}
	arr2 := [3]int{100, 200, 700}

	fmt.Println("arr1 == arr2: ", arr1==arr2)
	fmt.Println("arr1 != arr2: ", arr1!=arr2)
}