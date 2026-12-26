package list

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func Rpush(args []string) string {
	if len(args) < 2 {
		return "-ERR rpush requires at least 2 arguments\r\n"
	}
	store.Mu.Lock()
	defer store.Mu.Unlock()

	entry, exists := store.KeyStore[args[0]]

	if exists {
		if entry.DataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}
		entry.List = append(entry.List, args[1:]...)
	} else {
		list := args[1:]
		entry = &store.Entry{
			List:     list,
			DataType: "list",
		}
		store.KeyStore[args[0]] = entry
	}

	return fmt.Sprintf(":%d\r\n", len(entry.List))
}
