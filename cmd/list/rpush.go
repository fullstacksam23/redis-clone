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

	var resultLen int

	listKey := args[0]
	entry, exists := store.KeyStore[listKey]
	waiters, _ := store.Waiters[listKey]

	if exists {
		if entry.DataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}

		entry.List = append(entry.List, args[1:]...)
		resultLen = len(entry.List)

	} else {
		list := args[1:]
		entry = &store.Entry{
			List:     list,
			DataType: "list",
		}
		store.KeyStore[listKey] = entry
		resultLen = len(entry.List)
	}

	satistfied := 0

	for i := 0; i < len(waiters) && len(entry.List) > 0; i++ {
		waiter := waiters[i]

		poppedItem := entry.List[0]
		entry.List = entry.List[1:]

		waiter.Ch <- poppedItem
		satistfied++
	}
	store.Waiters[listKey] = waiters[satistfied:]
	if len(store.Waiters[listKey]) == 0 {
		delete(store.Waiters, listKey)
	}

	return fmt.Sprintf(":%d\r\n", resultLen)
}
