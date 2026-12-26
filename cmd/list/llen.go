package list

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func LLen(args []string) string {
	if len(args) != 1 {
		return "-ERR LLEN requires only 1 argument\r\n"
	}

	store.Mu.RLock()
	defer store.Mu.RUnlock()

	entry, exists := store.KeyStore[args[0]]

	if exists {
		if entry.DataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}
		return fmt.Sprintf(":%d\r\n", len(entry.List))
	}
	return ":0\r\n"
}
