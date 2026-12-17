package main

import (
	"fmt"
	"net"
)

func main() {

	listener, err := net.Listen("tcp", "127.0.0.1:9090")
	if err != nil {
		fmt.Println("Erro ao abrir a porta:", err)
		return
	}
	defer listener.Close()

	fmt.Println("Escuta aberta em", listener.Addr())

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Erro ao aceitar a conexão:", err)
			return
		}
		fmt.Println("Cliente conectado:", conn.RemoteAddr())
		fmt.Fprintln(conn, "Oi do servidor Go!")
		conn.Close()
	}
}
