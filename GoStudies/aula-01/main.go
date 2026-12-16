package main

import "fmt"

func escolherServidor(servidores []string, requisicao int) string {
	// Calcule o índice e devolva o servidor com return.
	indice := requisicao % len(servidores)
	return servidores[indice]

}

func main() {
	servidores := []string{"Servidor A", "Servidor B", "Servidor C", "Servidor D"}

	if len(servidores) == 0 {
		fmt.Println("Nenhum servidor disponível")
		return
	}

	for i := 0; i < 8; i++ {
		servidor := escolherServidor(servidores, i)
		fmt.Println(servidor)
	}
}
