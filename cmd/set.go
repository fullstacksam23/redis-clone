package cmd

import (
	"strconv"
	"strings"
	"sync"
	"time"
)

type Entry struct {
	value     string
	list      []string
	dataType  string
	expiresAt *time.Time
}

var keyStore = make(map[string]*Entry)
var mu sync.RWMutex
var expKeys = make(map[string]struct{})

func Set(args []string) (string, error) {
	var resp string
	if len(args) != 2 && len(args) != 4 {
		resp = "-ERR wrong number of arguments for 'set' command\r\n"
		return resp, nil
	}
	entry := Entry{
		value:     args[1],
		expiresAt: nil,
		dataType:  "string",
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
		entry.expiresAt = &expTime
	}

	mu.Lock()
	defer mu.Unlock()

	keyStore[args[0]] = &entry
	if entry.expiresAt != nil {
		expKeys[args[0]] = struct{}{}
	} else {
		delete(expKeys, args[0])
	}
	resp = "+OK\r\n"

	return resp, nil
}
