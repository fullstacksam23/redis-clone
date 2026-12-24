package cmd

import "fmt"

func LLen(args []string) string {
	if len(args) != 1 {
		return "-ERR LLEN requires only 1 argument\r\n"
	}

	mu.RLock()
	defer mu.RUnlock()

	entry, exists := keyStore[args[0]]

	if exists {
		if entry.dataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}
		return fmt.Sprintf(":%d\r\n", len(entry.list))
	}
	return ":0\r\n"
}
