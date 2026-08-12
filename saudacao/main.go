package main

import (
	"fmt"
)

func main() {

	var nome string
	var ano int
	fmt.Print("Digite seu nome: ")
	fmt.Scanln(&nome)

	fmt.Print("Digite seu ano de nascimento: ")
	fmt.Scanln(&ano)
	idade := 2026 - ano
	fmt.Printf("Olá %s, é um prazer lhe conhecer!Você tem cerca de %d anos.\n", nome, idade)
}
