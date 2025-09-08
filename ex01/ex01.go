package main

import (
	"fmt"
	"os"
)

func classificar_numero(num int) string {
	if num > 0 {
		return "Positivo"
	} else if num < 0 {
		return "Negativo"
	} else {
		return "Zero"
	}
}

func main() {
	var num int
	fmt.Printf("Digite um número inteiro: ")
	fmt.Fscanf(os.Stdin, "%d", &num)

	fmt.Printf(classificar_numero(num))
}
