package main

import (
	"bufio"
	"fmt"
	"net"
	"regexp"
	"strings"
	"sync"
)

var alphaNumericRegex = regexp.MustCompile("^[a-zA-Z0-9]+$")

type Users struct {
	list map[string]net.Conn
	mu   sync.Mutex
}

func AddUser(users *Users, name string, conn net.Conn) {
	users.mu.Lock()
	defer users.mu.Unlock()
	users.list[name] = conn
}

func DeleteUser(users *Users, name string) {
	if len(name) < 1{
		return
	}

	users.mu.Lock()
	defer users.mu.Unlock()
	delete(users.list, name)
	msg := fmt.Sprintf("* %s has left the room\n",name)
	for _, val := range users.list{
		val.Write([]byte(msg))
	}
}

func WriteToConn(users *Users, name string) {
	msg := fmt.Sprintf("* %s has entered the room\n", name)
	for key, val := range users.list {
		if key == name {
			continue
		}
		val.Write([]byte(msg))
	}
}

func GetAllExistingUsers(users *Users) string {
	msg := "* The room contains: "
	existingUser := []string{}

	for key := range users.list {
		existingUser = append(existingUser, key)
	}

	allUsers := strings.Join(existingUser, ", ")
	return msg + allUsers+"\n"
}

func SendMsg(users *Users, name string, msg string){
	usrMsg := fmt.Sprintf("[%s] %s\n", name, msg)
	for key, val := range users.list{
		if key == name{
			continue
		} 
		val.Write([]byte(usrMsg))
	}
}

func main() {
	listener, err := net.Listen("tcp", ":8900")
	users := Users{
		list: map[string]net.Conn{},
	}

	if err != nil {
		fmt.Println("Error starting server: ", err)
	}
	fmt.Println("TCP server is listening at 8900")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err)
		}
		go handleConnection(conn, &users)
	}
}

func handleConnection(conn net.Conn, users *Users) {
	name := ""
	defer func () {DeleteUser(users, name)}()
	defer conn.Close()
	conn.Write([]byte("Welcome to budgetchat! What shall I call you?\n"))
	scanner := bufio.NewScanner(conn)
	tempScanner := scanner.Scan()

	if tempScanner {
		name = scanner.Text()
	}

	_, ok := users.list[name]

	if !alphaNumericRegex.MatchString(name) || ok {
		conn.Write([]byte("Error: illegal user name\n"))
		return
	}

	WriteToConn(users, name)

	existingUsrMsg := GetAllExistingUsers(users)
	conn.Write([]byte(existingUsrMsg))

	AddUser(users, name, conn)

	for scanner.Scan() {
		line := scanner.Text()
		SendMsg(users,name,line)
	}
}
