package cmd

import "fmt"

func LPush(args []string) string {
	if len(args) < 2 {
		return "-ERR rpush requires at least 2 arguments\r\n"
	}
	mu.Lock()
	defer mu.Unlock()

	entry, exists := keyStore[args[0]]

	list := make([]string, len(args)-1)
	for i := len(args) - 1; i >= 1; i-- {
		list[len(args)-i-1] = args[i]
	}

	if exists {
		if entry.dataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}
		entry.list = append(list, entry.list...)
	} else {

		entry = &Entry{
			list:     list,
			dataType: "list",
		}
		keyStore[args[0]] = entry
	}

	return fmt.Sprintf(":%d\r\n", len(entry.list))
}
