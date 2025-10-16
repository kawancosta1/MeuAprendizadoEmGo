package main

import (
	"fmt"
	"encoding/json"
	"io"
	"os"  
	
)
type Item struct {
    NomeProduto string `json:"nome_produto"`
    Preco       float64 `json:"preco"`
}

type Pedido struct {
   IdProduto int `json:"id_pedido"`
   Produto Item `json:"item_detalhe"`
}


func main(){
  file, err := os.Open("arquivo.json")
      defer file.Close()


    jsonInput, err := io.ReadAll(file)
    if err != nil {
        fmt.Println("Erro ao ler o arquivo:", err)
        return
    }
    

	var p Pedido;
	    err = json.Unmarshal(jsonInput, &p)
		 if err != nil {
        fmt.Println("Erro ao decodificar JSON:", err)
        return
    }

	fmt.Printf("o nome é %d, e id é %s o preco é %f", p.IdProduto, p.Produto.NomeProduto, p.Produto.Preco);
 


}