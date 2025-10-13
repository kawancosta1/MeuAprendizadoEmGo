package main
import "fmt"

func main(){

x := 0;
	switch{

	case x > 1:
		fmt.Println("deucerto")
	case x < 1:
		fmt.Println("não deu certo")

	}

	i := 0
	for i < 10{
		i++
		if i == 5{break;}
		fmt.Println("chegamos")
	}


}