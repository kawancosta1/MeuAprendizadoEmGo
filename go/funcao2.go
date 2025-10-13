package main

import "fmt"

func main(){


	funcao := func(){
		fmt.Println("deu certo, ele executou uma das funções da lista")
	}
	funcao2 := func(){
		fmt.Println("deu certo, ele executou a segunda")
	}

	funcao3 := func(){
		fmt.Println("deu certo, ele executou a terceira")
	}

	test4("kawan","isa","cachorrão")
	test5(funcao,funcao2,funcao3)
}

//desse jeito, ele vai aceitar parâmetros quase ilimitados
func test4(valores...string){

	for _,x := range valores{
		fmt.Println(x)
	}
}

func test5(valores...func()){

	for _,x := range valores{
		x()

	}
}