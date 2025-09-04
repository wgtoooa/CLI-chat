package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
	"sync"
)

type User struct {
	conn     net.Conn
	username string
}

var (
	IdUser  = 1
	clients = make(map[*User]bool)
	mutex   = &sync.Mutex{}
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("Enter server address (e.g., :8080 for all interfaces): ")
	address, _ := reader.ReadString('\n')
	address = strings.TrimSpace(address)

	if address == "" {
		address = ":8080" // Слушаем все интерфейсы
	}

	fmt.Println("Starting server on", address)

	listener, err := net.Listen("tcp", address)
	if err != nil {
		fmt.Println("Failed to start server:", err)
		return
	}
	defer listener.Close()

	// Получаем реальный адрес сервера
	serverAddr := listener.Addr().String()
	fmt.Printf("Server is listening on %s\n", serverAddr)
	fmt.Println("Waiting for connections...")

	for {
		conn, err := listener.Accept()
		if err != nil {
			fmt.Println("Failed to accept connection:", err)
			continue
		}

		fmt.Printf("New connection from %s\n", conn.RemoteAddr())
		go handlerClient(conn)
	}
}

func handlerClient(conn net.Conn) {
	defer conn.Close()

	mutex.Lock()
	username := fmt.Sprintf("User%d", IdUser)
	client := &User{conn: conn, username: username}
	clients[client] = true
	IdUser++
	mutex.Unlock()

	fmt.Printf("%s connected from %s\n", username, conn.RemoteAddr())
	broadcast(fmt.Sprintf("%s joined the chat\n", username), client)

	reader := bufio.NewReader(conn)

	for {
		line, err := reader.ReadString('\n')
		if err != nil {
			fmt.Printf("%s disconnected\n", username)
			break
		}

		msg := fmt.Sprintf("%s: %s", username, strings.TrimSpace(line))
		fmt.Print(msg + "\n") // Логируем на сервере
		broadcast(msg+"\n", client)
	}

	mutex.Lock()
	delete(clients, client)
	mutex.Unlock()

	broadcast(fmt.Sprintf("%s left the chat\n", username), client)
	fmt.Printf("%s removed from clients\n", username)
}

func broadcast(msg string, sender *User) {
	mutex.Lock()
	defer mutex.Unlock()

	// Собираем список отключенных клиентов
	disconnectedClients := make([]*User, 0)

	for client := range clients {
		if client != sender {
			_, err := client.conn.Write([]byte(msg))
			if err != nil {
				fmt.Printf("Failed to send message to %s: %v\n", client.username, err)
				disconnectedClients = append(disconnectedClients, client)
			}
		}
	}

	// Удаляем отключенных клиентов после итерации
	for _, client := range disconnectedClients {
		delete(clients, client)
		fmt.Printf("Removed disconnected client: %s\n", client.username)
		client.conn.Close()
	}
}
