package main

import (
	// "bytes"
	"encoding/binary"
	"fmt"
	"io"
	"net"
)

func main() {
	listener, err := net.Listen("tcp", ":8900")

	if err != nil {
		fmt.Println("Failed to start TCP listener: ", err)
	}

	fmt.Println("TCP server listening on port 8900")

	for {
		conn, err := listener.Accept()

		if err != nil {
			fmt.Println("Failed to establish connection:", err)
		}
		go handleConnection(conn)
	}
}

func calcMean(priceMap map[int32]int32, start, end int32) int32 {	

	count := 0
	total := 0

	for time, price := range priceMap {
		if time >= start && time <= end {
			total += int(price)
			count++
		}
	}
	
	if count > 0 {
		mean := total / count
		fmt.Printf("Total: %d, Count: %d  Mean: %d\n",total, count, mean )
		return int32(mean)
	} else {
		return 0
	}

}

func handleConnection(conn net.Conn) {
	defer conn.Close()

	fmt.Println("Client connected:", conn.RemoteAddr().String())
	priceMap := map[int32]int32{}

	for {
		request := make([]byte, 9)
		_, err := io.ReadAtLeast(conn, request, 9)

		if err != nil {
			if err == io.ErrUnexpectedEOF || err == io.EOF{
				continue
			}
			fmt.Println("Error reading request: ", err)
			return
		}
		switch request[0] {
		case 'I':
			timeStamp := int32(binary.BigEndian.Uint32(request[1:5]))
			_, ok := priceMap[timeStamp]
			if ok {
				fmt.Println("Duplicate timestamp, ignoring insert: ", timeStamp)
				continue
			}
			priceMap[timeStamp] = int32(binary.BigEndian.Uint32(request[5:9]))
		case 'Q':
			start := int32(binary.BigEndian.Uint32(request[1:5]))
			end := int32(binary.BigEndian.Uint32(request[5:9]))
			mean := calcMean(priceMap, start, end)

			var response []byte = make([]byte, 4)
			binary.BigEndian.PutUint32(response, uint32(mean))
			_, err := conn.Write(response)

			if err != nil {
				fmt.Println("Error writing response: ", err)
			}
			// fmt.Printf("Response sent: %#v", response)
		}

	}

}
