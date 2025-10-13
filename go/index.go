package main

import "fmt"
import "errors"


func testErr() (string,error){

	return "",errors.New("test")
}

func testString() (string,int){

	return "test",2
}


func testError2() (retornaEla string, retornaErr error){
retornaEla = "test90876"
retornaErr = errors.New("deu ruim")
//aqui eu dei um naked return pois ele sabe que tem que tetornar 2 tipos 
//inclusive, isso é named return, ou seja, vc nomeia o return ao invés de dar tudo isso no return
return
	
}



func main() {
	//desse jeito, essa var pode receber qualquer tipo de valor, isso é muito útil
	var test2 interface{}
	test2 = 20
	//slice
	test3 := []string{"teste", "teste2", "teste3", "teste4"}
	test := "string"
	//o append é usado para inserir um novo valor em um slice ou array, com variavel = append(variavel,item)
	test3 = append(test3, "otavio")
	//o T mostra o tipo
	fmt.Printf("%s, %s,%d", test3, test, test2)
	//capacidade só em arrays
	fmt.Println(cap(test3))
	fmt.Println(len(test))

	test3 = append(test3, "kawan")

	var user User = User{
		Name:     "otavio",
		Age:      21,
		password: 120083298,
	}

	//acessando os dados da struct
	fmt.Println(user.Age)
	fmt.Println(user.Name)
	fmt.Println(user.password)

	if user.Age == 21 {
		fmt.Println("tudo errado, velho do caralho")
	}else {
		fmt.Println("joinha")
	}

	test,err := testErr()

	palavra,num := testString()

	test2,err2 := testError2()

	fmt.Println(test,err,palavra,num,test2,err2)

}

//se a letra é minuscula, a função é publica, caso seja maiuscula, ela é privada

type User struct {
	Name string
	Age  int
	//password em minusculo para ser privado
	password int
}

