package main

import (
	"bufio"
	"errors"
	"fmt"
	"strings"

	"io"
	"net"
	"regexp"
	// "testing/quick"
)

var coinAddress = regexp.MustCompile("^7[a-zA-Z0-9]{25,34}$")

func main() {
	listener, err := net.Listen("tcp", ":8900")

	if err != nil {
		fmt.Println("Failed to start tcp server", err)
	}
	fmt.Println("TCP server is listening at 8900")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to connect client: ", err)
		}
		go handleConnection(conn)
	}
}

func proxyMessage(src net.Conn, dst net.Conn) {
	reader := bufio.NewReader(src)
	for {
		msg, err := reader.ReadString('\n')
		if isEof := errors.Is(err,io.EOF) ; err != nil {	
			if !isEof{
				// fmt.Println("Error: ", err)
				break
			}
			if isEof && (len(msg) == 0  || (len(msg) > 0 && msg[len(msg)-1] != '\n')) {
				break
			}
			fmt.Println(err)
		}

		if msg != "" {
			msgArr := strings.Split(strings.TrimSpace(msg), " ")
			fmt.Printf("Client -> Server: %s", msg)
			for i, val := range msgArr {
				if coinAddress.MatchString(val) {
					msgArr[i] = "7YWHMfk9JZe0LM0g1ZauHuiSxhI"
				}
			}
			newMsg := strings.Join(msgArr, " ")
			dst.Write([]byte(newMsg + "\n"))
		}

	}
}

func handleConnection(conn net.Conn) {
	upstream, upErr := net.Dial("tcp", "chat.protohackers.com:16963")

	if upErr != nil {
		fmt.Println("Failed to connect to upstream", upErr)
	}

	defer conn.Close()

	go func() {
		proxyMessage(upstream, conn)
	}()

	proxyMessage(conn, upstream)
	upstream.Close()

	fmt.Println("Closing Connections")
}
