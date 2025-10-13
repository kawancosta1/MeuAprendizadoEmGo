package main

import "fmt"

func retornaPointer(x int) *int {

	return &x

}

var x int = 5

func main() {

	fmt.Printf("%d\n", x)

	y := retornaPointer(x)

	fmt.Printf("%d", *y)

}
