package main

import (
	"bufio"
	"fmt"
	"net"
)

func handleConnection(conn net.Conn) {
	defer conn.Close()
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("error  handler ", err)
			break
		}
		fmt.Printf("received message %s", message)
		conn.Write([]byte("Echo :" + message))
	}

}
