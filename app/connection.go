package main

import (
	"bufio"
	"fmt"
	"net"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/cmd"
)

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

		command := strings.ToLower(data[0])
		args := data[1:]
		var resp string

		switch command {

		case "ping":
			resp = "+PONG\r\n"
		case "echo":
			resp = cmd.Echo(args)
		case "set":
			resp, err = cmd.Set(args)
			if err != nil {
				resp = fmt.Sprintf("-ERR %s\r\n", err.Error())
			}
		case "get":
			resp = cmd.Get(args)
		case "rpush":
			resp = cmd.Rpush(args)
		case "lpush":
			resp = cmd.LPush(args)
		case "lrange":
			resp = cmd.LRange(args)
		case "llen":
			resp = cmd.LLen(args)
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
