package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
)

func handleClient(port string, host string) {
	conn, err := net.Dial("tcp", host)
	if err != nil {
		fmt.Println("error handling connection ", err)
		return

	}
	defer conn.Close()
	reader := bufio.NewReader(os.Stdin)
	for {

		fmt.Println("Enter message  > ")
		message, _ := reader.ReadString('\n')
		_, err := conn.Write([]byte(message))
		if err != nil {
			fmt.Println("failed to send message", err)
			return

		}
		response, err := bufio.NewReader(conn).ReadString('\n')
		if err != nil {
			fmt.Println("failed to  received message ", err)
			return
		}
		fmt.Print("server echo " + response)
	}

}
