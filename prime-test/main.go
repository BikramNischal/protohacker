package main

import (
	// "bytes"
	"encoding/json"
	"fmt"
	"io"

	// "io"
	"net"
	// "strings"
	"bufio"
	"math"
	"math/big"
)

type Request struct {
	Method string   `json:"method"`
	Number *float64 `json:"number"`
}

type RequestBig struct {
	Method string `json:"method"`
	Number *big.Int `json:"number"`
}

type Response struct {
	Method string `json:"method"`
	Prime  bool   `json:"prime"`
}

func main() {
	listener, err := net.Listen("tcp", ":8900")

	if err != nil {
		fmt.Println("Error creating tcp server", err)
	}
	defer listener.Close()
	fmt.Println("TCP listening at port 8900")

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Error connection a client", err)
		}

		go handleConnection(conn)
	}

}

func isFloat(num float64) bool {
	ceilNum := math.Ceil(num)
	floorNum := math.Floor(num)

	if ceilNum != floorNum || num < 2 {
		return true
	}
	return false
}

func isPrime(num *big.Int) bool {
	if num == nil || num.Sign() <= 0{
		return false
	}
	return num.ProbablyPrime(20)
}

func handleConnection(conn net.Conn) {

	defer conn.Close()
	fmt.Println("Client " + conn.RemoteAddr().String() + " Connected!")
	reader := bufio.NewReader(conn)

	for {
		data, err := reader.ReadString('\n')
		if err != nil {
			if err == io.EOF {
				conn.Close()
			}
			fmt.Println("Error reading data", err)
			return
		}

		jsonString := data[:len(data)-1]
		fmt.Println(jsonString)

		var request Request
		err = json.Unmarshal([]byte(jsonString), &request)

		if err != nil {
			fmt.Println("Failed to parse Json", err)
			conn.Write([]byte(jsonString))
			return
		}

		if request.Number == nil {
			conn.Write([]byte(jsonString))
			return
		}

		isFloat := isFloat(*request.Number)

		var response Response
		if isFloat {
			response = Response{
				Method: request.Method,
				Prime:  false,
			}
		} else {
			var requestBig RequestBig
			err = json.Unmarshal([]byte(jsonString), &requestBig)

			if err != nil {
				fmt.Println("Failed to parse Json", err)
				conn.Write([]byte(jsonString))
				return
			}

			prime := isPrime(requestBig.Number)
			response = Response{
				Method: request.Method,
				Prime:  prime,
			}
		}

		encoded, err := json.Marshal(response)

		if err != nil {
			fmt.Println("Failed to encode data to Json", err)
			return
		}
		fmt.Println("Response:", response, " Request :", request)
		encoded = append(encoded, byte('\n'))

		conn.Write(encoded)

	}
}
