package main

import (
	"bytes"
	"fmt"
	"net"
	"os"
)

const (
	SERVER_HOST = "0.0.0.0"
	SERVER_PORT = ":8900"
	SERVER_TYPE = "udp"
)

type Store map[string]string

// type KeyValueStore interface{
// 	insert(string, string)
// 	retrieve(string) string
// }

func (s Store) insert(key, value string) {
	if key == "version" {
		return
	}
	s[key] = value
}

func (s Store) retrieve(key string) string {
	val, ok := s[key]
	if ok {
		return val
	}
	return ""
}

func main() {
	serverAddr, err := net.ResolveUDPAddr(SERVER_TYPE, SERVER_HOST+SERVER_PORT)

	if err != nil {
		fmt.Println("Error starting UDP server", err)
		os.Exit(1)
	}

	uDatabase := Store{}
	uDatabase["version"] = "Hello world"

	conn, err := net.ListenUDP(SERVER_TYPE, serverAddr)
	
	if err != nil {
		fmt.Println("Error listening: ", err)
	}
	fmt.Printf("Listening on %s%s\n", SERVER_HOST, SERVER_PORT)
	defer conn.Close()
	

	buffer := make([]byte, 1000)

	for {
		n, clientAddr, err := conn.ReadFromUDP(buffer)
		if err != nil {
			fmt.Println("Error reading: ", err)
			continue
		}
		fmt.Printf("%#v\n",clientAddr)

		data := buffer[:n]

		key, value, found := bytes.Cut(data, []byte("="))
		fmt.Println(string(data))

		if found {		
			// fmt.Println(string(key)+":"+string(value))
			uDatabase.insert(string(key), string(value))
			// fmt.Printf("%#v\n",uDatabase)
		} else {
			val := uDatabase.retrieve(string(key))
			_, err = conn.WriteToUDP([]byte(string(key)+"="+string(val)), clientAddr)
		}
		// buffer = make([]byte,1000)
	}
}
