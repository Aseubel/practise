package main

import (
	"bufio"
	"net"
	"os"
)

func main() {
	tcpAddr, _ := net.ResolveTCPAddr("tcp", "localhost:8080")
	tcp, _ := net.DialTCP("tcp", nil, tcpAddr)
	reader := bufio.NewReader(os.Stdin)
	for {
		bytes, _, _ := reader.ReadLine()
		if string(bytes) == "exit" {
			break
		}
		tcp.Write(bytes)
	}
	tcp.Close()
}
