package main

import (
	"fmt"
	"net"
)

func main() {
	messageChan := make(chan string)

	serveradddres := "localhost:8080"
	conn, _ := net.Dial("tcp", serveradddres)
	defer close(messageChan)
	defer conn.Close()
	go readLine(conn, messageChan)
	if serverAnswer := <-messageChan; serverAnswer != "OK\n" {
		fmt.Println("not OK")
	} else {
		fmt.Print(serverAnswer)
	}
}
func readLine(conn net.Conn, messageChan chan string) {
	defer conn.Close()
	buf := make([]byte, 1024)
	n, err := conn.Read(buf)
	if err != nil {
		close(messageChan)
		return
	}
	messageChan <- string(buf[:n])
}
