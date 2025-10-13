package main

import (
	"fmt"
	"net/http"
)

func main() {

	http.HandleFunc("/", olaHandler)

	// Associa o caminho "/sobre" ao novo handler "sobreHandler"
	http.HandleFunc("/sobre", sobreHandler)

	http.HandleFunc("/kawan", eu)

	fmt.Println("Servidor iniciado na porta 8080...")
	// Inicia o servidor e o faz escutar na porta 8080
	http.ListenAndServe(":8080", nil)
}

// O handler para o caminho "/"
func olaHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Olá, Go!")
}

// O novo handler para o caminho "/sobre"
func sobreHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintf(w, "Esta é a página Sobre.")
}

func eu(w http.ResponseWriter, r *http.Request) {

	fmt.Fprintf(w, "eu sou o kawan, otários")

}
