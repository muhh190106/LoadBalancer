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

		buffer := make([]byte, 1024)
		n, err := conn.Read(buffer)

		if n > 0 {
			fmt.Printf("%s", buffer[:n])
		}
		if err != nil {
			fmt.Println("A leitura terminou:", err)
		}

		corpo := "Olá, Go!"

		fmt.Fprintf(conn, "HTTP/1.1 200 OK\r\n"+
			"Content-Type: text/plain\r\n"+
			"Content-Length: %d\r\n"+
			"Connection: close\r\n"+
			"\r\n"+
			"%s", len(corpo), corpo)

		conn.Close()
	}
}
