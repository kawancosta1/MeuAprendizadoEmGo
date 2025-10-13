package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	var nome string

	fmt.Scanln(&nome)

	var tamanho int = utf8.RuneCountInString(nome)
	flagI := 0
	flagA := 0
	flagN := 0
	for i := 0; i < tamanho; i++ {

		if nome[i] == 'i' || nome[i] == 'I' {
			flagI++

		}
		if nome[i] == 'a' || nome[i] == 'A' {
			flagA++

		}
		if nome[i] == 'n' || nome[i] == 'N' {
			flagN++

		}

		if flagI >= 1 && flagA >= 1 && flagN >= 1 {
			fmt.Println("Found!")
		}

	}
	fmt.Println("Not Found!")

}
