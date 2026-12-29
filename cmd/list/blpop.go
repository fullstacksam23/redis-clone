package list

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func BLPop(args []string) string {
	if len(args) != 2 {
		return "-ERR BLPOP accepts only 2 arguments.\r\n"
	}

	listKey := args[0]
	_, err := strconv.Atoi(args[1]) // TODO this is timeout
	if err != nil {
		return "-ERR BLPOP requires a valid integer as timeout argument.\r\n"
	}

	store.Mu.Lock()
	entry, exists := store.KeyStore[listKey]

	if exists && entry.DataType != "list" {
		store.Mu.Unlock()
		return "-ERR LPOP expects a key of 'list' datatype. \r\n"
	}

	var sb strings.Builder
	sb.WriteString("*2\r\n")
	fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(listKey), listKey)

	var poppedItem string
	//blocking case
	if !exists || len(entry.List) == 0 {
		ch := make(chan string)
		waiter := store.Waiter{Ch: ch}
		store.Waiters[listKey] = append(store.Waiters[listKey], waiter)

		store.Mu.Unlock()
		poppedItem = <-ch //block until some value is recieved
		// TODO implement timeout
	} else {
		poppedItem = entry.List[0]
		entry.List = entry.List[1:]
		store.Mu.Unlock()
	}

	fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(poppedItem), poppedItem)
	return sb.String()
}
