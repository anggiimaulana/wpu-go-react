package main

import "fmt"

func main() {
	var numbers [5]int = [5]int{100, 99, 84, 55, 21}
	fmt.Println(numbers)
	fmt.Println(numbers[4])
	numbers[4] = 79
	fmt.Println("Ini adalah index ke-5:", numbers[4])
	fmt.Println(numbers)
}