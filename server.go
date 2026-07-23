package main

import "net"

func main() {
	listener, _ := net.Listen("tcp", "localhost:8080") //открываем слуш-й сокет
	for {
		conn, err := listener.Accept() //принимаем TCP-соединение от клиента и создаем новвый сокет
		if err != nil {
			continue
		}
		go handleClient(conn) //обрабатываем запросы клиента в отдельной го-рутине

	}

}
func handleClient(conn net.Conn) {
	defer conn.Close() //закрываем сокет при выходе из функции

	conn.Write([]byte("OK\n"))

}
