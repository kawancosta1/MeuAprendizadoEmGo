package main

import "fmt"

func main(){
arr := [7]string{"This", "is", "the", "tutorial",
                         "of", "Go", "language"}

test := []string{"kawan"}
//ele pega do 1 ao 6
 myslice := arr[1:6]

	fmt.Println(test,myslice)



	//onde eu coloquei essa barrinha, é pq eu esquolhi não pegar o indice
	for _, value := range myslice{
		fmt.Println(value)
	}

}