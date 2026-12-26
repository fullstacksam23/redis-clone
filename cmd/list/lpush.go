package list

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func LPush(args []string) string {
	if len(args) < 2 {
		return "-ERR rpush requires at least 2 arguments\r\n"
	}
	store.Mu.Lock()
	defer store.Mu.Unlock()

	entry, exists := store.KeyStore[args[0]]

	list := make([]string, len(args)-1)
	for i := len(args) - 1; i >= 1; i-- {
		list[len(args)-i-1] = args[i]
	}

	if exists {
		if entry.DataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}
		entry.List = append(list, entry.List...)
	} else {

		entry = &store.Entry{
			List:     list,
			DataType: "list",
		}
		store.KeyStore[args[0]] = entry
	}

	return fmt.Sprintf(":%d\r\n", len(entry.List))
}
