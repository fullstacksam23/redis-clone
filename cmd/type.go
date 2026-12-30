package cmd

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func TypeCmd(args []string) string {
	if len(args) != 1 {
		return "-ERR TYPE accepts a single argument only.\r\n"
	}

	store.Mu.RLock()
	defer store.Mu.RUnlock()
	entry, exists := store.KeyStore[args[0]]
	if !exists {
		return "+none\r\n"
	}
	return fmt.Sprintf("+%s\r\n", entry.DataType)
}
