package main

import (
	"fmt"
)

func conversor(Celsius float64) float64 {

	f := (Celsius * 9 / 5) + 32
	fmt.Printf("A temperatura %.2f em fahrenheit é: %.2f \n", Celsius, f)

	return f
}

func classificador(numero int) string {

	switch {

	case numero < 0:
		return "negativo"
	case numero > 0:
		return "positivo")
	default:
		return "zero"

	}

}

func minMax(lista []int) (int, int) {
	menor := lista[0]
	maior := lista[0]

	for i := 1; i < len(lista); i++ {
		if lista[i] < menor {
			menor = lista[i]
		}

		if lista[i] > maior {
			maior = lista[i]
		}
	}

	return menor, maior
}

func main() {

	// var celsius float64
	// fmt.Print("Digite a temperatura em Celsius:")
	// fmt.Scanln(&celsius)

	// f := conversor(celsius)

	// fmt.Printf("deu certo %.2f \n", f)

	lista := []int{3, 7, 1, 9, 4}
	min, max := minMax(lista)
	fmt.Printf("O menor numero da lista é: %d e o maior é: %d \n", min, max)
}
