package main

import (
	"fmt"
	"os"
)

func parOuImpar(num int) string {
	switch num % 2 {
	case 0:
		return "O número é par"
	// -1 caso o número digitado seja negativo
	case 1, -1:
		return "O número é ímpar"
	default:
		return "Indefinido"
	}
}

func main() {
	var num int

	fmt.Printf("Digite um número inteiro: ")
	fmt.Fscanf(os.Stdin, "%d", &num)

	fmt.Printf(parOuImpar(num))
}
