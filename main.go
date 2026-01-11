package main

import (
	"fmt"
	"net"
)

func mainapp() {
	listener, err := net.Listen("tcp", ":8001")
	if err != nil {

		fmt.Println("failed  to listen  port ", err)
		return
	}
	defer listener.Close()

	fmt.Println("server listen on port 8001")
	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("failed to  accept  connection ")
			continue
		}
		go handleConnection(conn)
		go handleClient("8001", "localhost:8001")
	}
}
func main() {
	conn, err := net.Dial("tcp", "127.0.0.1:8001")
	if err != nil {
		fmt.Println("error hanling  ", err)
	}
	defer conn.Close()
	conn.Write([]byte("hello  golang \n"))
	buf := make([]byte, 128)
	n, _ := conn.Read(buf)
	fmt.Println("server recived ", string(buf[:n]))
}
