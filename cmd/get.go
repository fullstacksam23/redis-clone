package cmd

import (
	"fmt"
	"time"
)

func Get(args []string) string {
	if len(args) != 1 {
		return "-ERR wrong number of arguments for 'get' command\r\n"
	}

	key := args[0]

	mu.Lock()
	defer mu.Unlock()

	val, exists := keyStore[key]
	if val.dataType == "list" {
		return "-ERR wrong data type requested"
	}
	if !exists {
		return "$-1\r\n"
	}

	if val.expiresAt != nil && !time.Now().Before(*val.expiresAt) {
		delete(keyStore, key)
		delete(expKeys, key)
		return "$-1\r\n"
	}

	return fmt.Sprintf("$%d\r\n%s\r\n", len(val.value), val.value)
}
