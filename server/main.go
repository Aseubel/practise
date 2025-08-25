package main

import (
	"errors"
	"fmt"
	"io"
	"net"
)

func main() {
	addr, _ := net.ResolveTCPAddr("tcp", "localhost:8080")
	listener, _ := net.ListenTCP("tcp", addr)
	for {
		tcp, err := listener.AcceptTCP()
		if err != nil {
			return
		}
		go handleConnection(tcp)
	}
}

func handleConnection(tcp *net.TCPConn) {
	fmt.Println("建立连接: ", tcp.RemoteAddr())
	for {
		buf := make([]byte, 1024)
		n, err := tcp.Read(buf)
		if err != nil {
			if errors.Is(err, io.EOF) {
				fmt.Println("连接已关闭或读取完毕")
				return
			} else {
				fmt.Println("读取连接时发生错误:", err)
				return
			}
		}
		fmt.Println("接收到的数据: " + string(buf[:n]))
	}
}
