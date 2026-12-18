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

		buffer := make([]byte, 1024)

		for {
			n, err := conn.Read(buffer)

			if n > 0 {
				fmt.Printf("Li %d bytes: %q\n", n, buffer[:n])
				conn.Write(buffer[:n])
			}
			if err != nil {
				fmt.Println("A leitura terminou:", err)
				break
			}
		}
		conn.Close()
	}
}
