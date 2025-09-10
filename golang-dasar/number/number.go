package main

import "fmt"

func main() {
	// signed int
	var i8 int8 = 127
	var i16 int16 = 3222
	var i32 int32 = 2147483647
	var i64 int64 = 9223372036854775807
	var i int = -100

	// unsigned int
	var ui8 uint8 = 255
	var ui16 uint16 = 65535
	var ui32 uint32 = 4294967295
	var ui64 uint64 = 18446744073709551615

	fmt.Println("Signed Int:")
	fmt.Printf("i8  : %v\n", i8)
	fmt.Printf("i16 : %v\n", i16)
	fmt.Printf("i32 : %v\n", i32)
	fmt.Printf("i64 : %v\n", i64)
	fmt.Printf("i   : %v\n", i)

	fmt.Println("\nUnsigned Int:")
	fmt.Printf("ui8  : %v\n", ui8)
	fmt.Printf("ui16 : %v\n", ui16)
	fmt.Printf("ui32 : %v\n", ui32)
	fmt.Printf("ui64 : %v\n", ui64)
}