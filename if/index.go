package main

import "fmt"
import "errors"

type User struct{

	Name string
	Age int
	password int

}

func test() string{
	return "test"
}
func test2() (string, error){
	return "test",errors.New("test")
}

func main(){

	var Usuario User = User{Name:"kawan", Age:21,password:193010}

	fmt.Println(Usuario.Age,Usuario.Name,Usuario.password)

	if retorno := test(); retorno == "test"{
		fmt.Println("verdadeiro")
	}else{
		fmt.Println("falso mais que todes")
	}

	//outra coisa bacana de fazer também, é na hora de atribuir uma variável, sendo uma função ou um valor normal, faça isso:

	if retorno1, err := test2(); err != nil{
		fmt.Println("deu ruim");
	}else{
		fmt.Println(retorno1)
	}

}