package main

import (
	"fmt"
	"slices"
)

func dobraSlice(num []int) []int {

	res := make([]int,len(num))
	size := len(res)
	for i := 0; i < size; i++ {

		num[i] = num[i] * 2

	}

	return res

}

func estatistica(notas []float64) (float64, float64) {
	maior := notas[0]
	var total float64
	var media float64
	var tamanho float64
	tamanho = float64(len(notas))
	for _, v := range notas {

		if v > maior {
			maior = v
		}

	}

	for _, v := range notas {

		total += v
	}

	media = total / tamanho

	return maior, media

}

func unico(num []int) []int {

	size := len(num)

	for i := 1; i < size; i++ {

		if num[i] == num[i-1] {

			num = slices.Delete(num, i, i+1)
			//if i delete an element, i should reduce the size of slice
			size--
			//and if the size it is smaller, i shoud Put in order the slice
			i--

		}

	}

	return num

}

func main() {
	//esse 3 e 5 é o tamanho e a capacidade do slice
	s := []float64{2, 2, 3, 3, 5, 7, 7, 11, 13}
	// s = dobraSlice(s)
	// for i := 0; i < len(s); i ++{

	// 	fmt.Printf("%d\n",s[i]);

	// // }

	// s = unico(s)
	// for i := 0; i < len(s); i++ {

	// 	fmt.Printf("%d\n", s[i])

	// }
	maior, media := estatistica(s)
	fmt.Printf("maior é: %.2f e a média é %.2f\n", maior, media)

}
