package list

import (
	"fmt"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func LPop(args []string) string {
	if len(args) != 1 {
		return "-ERR LPOP accepts a single argument only.\r\n"
	}

	store.Mu.Lock()
	defer store.Mu.Unlock()

	entry, exists := store.KeyStore[args[0]]

	if !exists {
		return "$-1\r\n"
	}

	if entry.DataType != "list" {
		return "-ERR LPOP expects a key of 'list' datatype. \r\n"
	}

	if len(entry.List) == 0 {
		return "$-1\r\n"
	}

	poppedItem := entry.List[0]
	entry.List = entry.List[1:]
	if len(entry.List) == 0 {
		delete(store.KeyStore, args[0])
	}

	return fmt.Sprintf("$%d\r\n%s\r\n", len(poppedItem), poppedItem)
}
