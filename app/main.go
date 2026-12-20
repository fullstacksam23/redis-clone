package main

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
)

func main() {
	fmt.Println("Logs from your program will appear here!")

	// Uncomment the code below to pass the first stage

	l, err := net.Listen("tcp", "0.0.0.0:6379")
	if err != nil {
		fmt.Println("Failed to bind to port 6379")
		os.Exit(1)
	}
	for {
		conn, err := l.Accept()
		if err != nil {
			fmt.Println("Error accepting connection: ", err.Error())
			continue
		}
		go handleConnection(conn)

	}
}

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

		if cmd == "ping" {
			_, err = conn.Write([]byte("+PONG\r\n"))
			if err != nil {
				fmt.Println("Error responding to connection")
				break
			}
		} else if cmd == "echo" {
			if len(args) != 1 {
				conn.Write([]byte("-ERR wrong number of arguments for 'echo' command\r\n"))
				continue
			}

			response := fmt.Sprintf("$%d\r\n%s\r\n", len(args[0]), args[0])
			_, err := conn.Write([]byte(response))
			if err != nil {
				fmt.Println("Error responding to connection:", err)
				break
			}
		}

	}
}

// parses RESP Arrays
func parseResp(reader *bufio.Reader) ([]string, error) {

	var invalidErr = errors.New("Parsing Error: Invalid format")
	res := make([]string, 0)

	line, err := reader.ReadString('\n')
	if err != nil {
		return res, err
	}
	line = strings.TrimSuffix(line, "\r\n")

	if len(line) == 0 || line[0] != '*' {
		return nil, invalidErr
	}

	items, err := strconv.Atoi(line[1:])
	if err != nil {
		return nil, err
	}

	for i := 0; i < items; i++ {
		line, err = reader.ReadString('\n')
		if err != nil {
			return nil, err
		}

		line = strings.TrimSuffix(line, "\r\n")

		// parse a bulk string
		if line[0] == '$' {
			chars, err := strconv.Atoi(line[1:])
			if err != nil {
				return nil, err
			}

			// Read chars no of bytes.
			word := make([]byte, chars)
			_, err = io.ReadFull(reader, word)
			if err != nil {
				return nil, err
			}

			// remove trailing CRLF.
			ending := make([]byte, 2)
			_, err = io.ReadFull(reader, ending)
			if err != nil {
				return nil, err
			}

			if string(ending) != "\r\n" {
				return nil, errors.New("invalid bulk string terminator")
			}

			res = append(res, string(word))
		} else {
			return nil, errors.New("unexpected starting character")
		}
	}

	return res, nil
}
