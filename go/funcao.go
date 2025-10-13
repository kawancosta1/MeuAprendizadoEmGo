package main
	import "fmt"

	func main2(){
		 
//intacio uma varivael/funcao, passo ela como argumento para outra função que recebe funções como argumenton e manipulam elas
		funcTest := func(test string, idade int){
			fmt.Println(test,idade)
		}

		test(funcTest)

		test2()

	}

	func test(value func(string,int)){

		value("otavio",21)

	}

	func test2(){
		//uma função anonima, posso passar os parametros no fial dela,
		func(valor string, num int){
			fmt.Println("tudo errado essa merda",valor,num)
		}("kawan",21)
	}