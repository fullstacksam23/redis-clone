package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"
)

var keyStore = make(map[string]string)

func handleConnection(conn net.Conn) {
	defer conn.Close()

	reader := bufio.NewReader(conn)

	for {
		data, err := parseResp(reader)
		if err != nil {
			fmt.Println("Error parsing command:", err)
			break
		}
		if len(data) == 0 {
			fmt.Println("Error getting command")
			break
		}

		cmd := strings.ToLower(data[0])
		args := data[1:]
		var resp string

		switch cmd {

		case "ping":
			resp = "+PONG\r\n"

		case "echo":
			if len(args) != 1 {
				resp = "-ERR wrong number of arguments for 'echo' command\r\n"
			} else {
				resp = fmt.Sprintf("$%d\r\n%s\r\n", len(args[0]), args[0])
			}

		case "set":
			if len(args) != 2 {
				resp = "-ERR wrong number of arguments for 'set' command\r\n"
				break
			}
			keyStore[args[0]] = args[1]
			resp = "+OK\r\n"

		case "get":
			if len(args) != 1 {
				resp = "-ERR wrong number of arguments for 'get' command\r\n"
				break
			}
			val, exists := keyStore[args[0]]
			if !exists {
				resp = "$-1\r\n"
				break
			}
			resp = fmt.Sprintf("$%d\r\n%s\r\n", len(val), val)

		default:
			resp = "-ERR unknown command\r\n"
		}

		err = sendResponse(conn, resp)
		if err != nil {
			fmt.Println(err)
			break
		}
	}
}

func sendResponse(conn net.Conn, response string) error {
	_, err := conn.Write([]byte(response))
	if err != nil {
		fmt.Println("Error responding to connection")
		return err
	}
	return nil
}
