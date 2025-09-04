package main

import (
	"bufio"
	"fmt"
	"net"
	"os"
	"strings"
)

func main() {
	reader := bufio.NewReader(os.Stdin)
	fmt.Print("address: ")
	address, _ := reader.ReadString('\n')
	fmt.Println("Connected to chat...")

	conn, err := net.Dial("tcp", strings.TrimSpace(address))
	if err != nil {
		fmt.Println("failed connecting to chat", err)
	}
	defer conn.Close()

	fmt.Printf("You can send message to chat \n")

	go readMessage(conn)

	scanner := bufio.NewScanner(os.Stdin)
	for scanner.Scan() {
		text := scanner.Text()
		if text == "/exit" {
			fmt.Println("Exiting...")
			return
		}
		if text == "\n" || text == "" {
			continue
		}
		_, err = conn.Write([]byte(text + "\n"))
		if err != nil {
			fmt.Println("failed sending to chat", err)
			return
		}
	}

}

func readMessage(conn net.Conn) {
	reader := bufio.NewReader(conn)

	for {
		message, err := reader.ReadString('\n')
		if err != nil {
			fmt.Println("failed reading message", err)
			os.Exit(500)
		}
		fmt.Print(message)
	}
}
