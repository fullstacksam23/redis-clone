package list

import (
	"fmt"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func LPop(args []string) string {
	if len(args) > 2 {
		return "-ERR LPOP accepts a maximum of two arguments only.\r\n"
	}
	if len(args) < 1 {
		return "-ERR LPOP requires at least one argument.\r\n"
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

	var sb strings.Builder
	if len(args) == 2 {
		qty, err := strconv.Atoi(args[1])
		if err != nil {
			return fmt.Sprintf("-ERR: %s\r\n", err)
		}
		if qty < 0 {
			return "-ERR value is out of range, must be positive\r\n"
		}
		if qty > len(entry.List) {
			qty = len(entry.List)
		}

		fmt.Fprintf(&sb, "*%d\r\n", qty)

		for _, item := range entry.List[:qty] {
			fmt.Fprintf(&sb, "$%d\r\n", len(item))
			fmt.Fprintf(&sb, "%s\r\n", item)
		}
		entry.List = entry.List[qty:]
	} else {
		poppedItem := entry.List[0]
		entry.List = entry.List[1:]
		fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(poppedItem), poppedItem)
	}

	if len(entry.List) == 0 {
		delete(store.KeyStore, args[0])
	}

	return sb.String()
}
