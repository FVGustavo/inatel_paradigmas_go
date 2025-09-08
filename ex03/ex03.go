package main

import (
	"fmt"
	"os"
)

func fibonacci(n int) {
	if n <= 0 {
		return
	}
	a0, a1 := 0, 1

	for i := 0; i < n; i++ {
		fmt.Printf("%d, ", a0)
		a0, a1 = a1, a0+a1
	}
}

func main() {
	var n int
	fmt.Printf("Digite a quantidade de números da sequência de Fibonacci que deseja ver: ")
	fmt.Fscanf(os.Stdin, "%d", &n)

	fibonacci(n)
}
