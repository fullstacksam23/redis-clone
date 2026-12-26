package cmd

import (
	"strconv"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func Set(args []string) (string, error) {
	var resp string
	if len(args) != 2 && len(args) != 4 {
		resp = "-ERR wrong number of arguments for 'set' command\r\n"
		return resp, nil
	}
	entry := store.Entry{
		Value:     args[1],
		ExpiresAt: nil,
		DataType:  "string",
	}

	if len(args) == 4 {
		exp := strings.ToLower(args[2])
		amt, err := strconv.Atoi(args[3])

		if err != nil {
			return "", err
		}
		if amt <= 0 {
			return "-ERR expiry time should be > 0\r\n", nil
		}

		var expTime time.Time

		switch exp {
		case "ex":
			expTime = time.Now().Add(time.Duration(amt) * time.Second)
		case "px":
			expTime = time.Now().Add(time.Duration(amt) * time.Millisecond)
		default:
			resp = "ERR unknown arguments \r\n"
			return resp, nil
		}
		entry.ExpiresAt = &expTime
	}

	store.Mu.Lock()
	defer store.Mu.Unlock()

	store.KeyStore[args[0]] = &entry
	if entry.ExpiresAt != nil {
		store.ExpKeys[args[0]] = struct{}{}
	} else {
		delete(store.ExpKeys, args[0])
	}
	resp = "+OK\r\n"

	return resp, nil
}
