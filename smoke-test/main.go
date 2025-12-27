package main

import (
	"bytes"
	"fmt"
	"io"
	"net"
)



func main () {
	listener, err := net.Listen("tcp", ":8900");

	if err != nil {
		fmt.Println("Error listening ", err )	
	}	
	defer listener.Close()
	fmt.Println("TCP listening at port 8900")
	for{
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection", err)
			continue
		}
		go handleConnection(conn)
	}
}

func handleConnection(conn net.Conn){
	defer conn.Close()
	fmt.Println("Connecting to client: ", conn.RemoteAddr().String())
	var buf bytes.Buffer

	_, err := io.Copy(&buf, conn)

	if err != nil{
		fmt.Printf("Error reading from connection: %v\n", err)
	}

	_, err = conn.Write(buf.Bytes())


	if err != nil{
		fmt.Printf("Error writing to connection: %v\n", err)
	}
}
