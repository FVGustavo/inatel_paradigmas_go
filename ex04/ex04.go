package main

import (
	"fmt"
	"os"
)

func verificarLogin(usuario, senha string) bool {
	if usuario == "senha" && senha == "admin" {
		return true
	}
	return false
}

func main() {
	for {
		var usuario, senha string
		fmt.Printf("Digite o nome de usuário: ")
		fmt.Fscanf(os.Stdin, "%s", &usuario)

		fmt.Printf("Digite a senha: ")
		fmt.Fscanf(os.Stdin, "%s", &senha)

		if verificarLogin(usuario, senha) {
			fmt.Printf("Login bem-sucedido!\n")
			break
		} else {
			fmt.Printf("Usuário ou senha incorretos. Tente novamente.\n")
		}
	}
}
