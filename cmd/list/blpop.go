package list

import (
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func BLPop(args []string) string {
	if len(args) != 2 {
		return "-ERR BLPOP accepts only 2 arguments.\r\n"
	}

	listKey := args[0]
	timeout, err := strconv.ParseFloat(args[1], 64)
	if err != nil {
		return "-ERR BLPOP requires a valid float64 as timeout argument.\r\n"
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

		if timeout == 0 {
			poppedItem = <-ch
		} else {
			select {
			case poppedItem = <-ch:

			case <-time.After(time.Duration(timeout * float64(time.Second))):
				// Timeout reached
				store.Mu.Lock()

				waiters := store.Waiters[listKey]
				for i, waiter := range waiters {
					if waiter.Ch == ch {
						waiters = append(waiters[:i], waiters[i+1:]...)
						break
					}
				}

				if len(waiters) == 0 {
					delete(store.Waiters, listKey)
				} else {
					store.Waiters[listKey] = waiters
				}

				store.Mu.Unlock()

				return "*-1\r\n"
			}
		}
	} else {
		poppedItem = entry.List[0]
		entry.List = entry.List[1:]
		store.Mu.Unlock()
	}

	fmt.Fprintf(&sb, "$%d\r\n%s\r\n", len(poppedItem), poppedItem)
	return sb.String()
}
