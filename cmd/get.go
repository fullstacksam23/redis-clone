package cmd

import (
	"fmt"
	"time"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func Get(args []string) string {
	if len(args) != 1 {
		return "-ERR wrong number of arguments for 'get' command\r\n"
	}

	key := args[0]

	store.Mu.Lock()
	defer store.Mu.Unlock()

	val, exists := store.KeyStore[key]
	if val.DataType == "list" {
		return "-ERR wrong data type requested"
	}
	if !exists {
		return "$-1\r\n"
	}

	if val.ExpiresAt != nil && !time.Now().Before(*val.ExpiresAt) {
		delete(store.KeyStore, key)
		delete(store.ExpKeys, key)
		return "$-1\r\n"
	}

	return fmt.Sprintf("$%d\r\n%s\r\n", len(val.Value), val.Value)
}
