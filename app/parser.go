package main

import (
	"bufio"
	"errors"
	"io"
	"strconv"
	"strings"
)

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
