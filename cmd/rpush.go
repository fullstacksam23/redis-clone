package cmd

import "fmt"

func Rpush(args []string) string {
	if len(args) != 2 {
		return "-ERR rpush requires 2 arguments\r\n"
	}
	mu.Lock()
	defer mu.Unlock()

	entry, exists := keyStore[args[0]]
	var length int
	if exists {
		if entry.dataType != "list" {
			return "-ERR WRONGTYPE\r\n"
		}
		entry.list = append(entry.list, args[1])
		length = len(entry.list)
	} else {
		list := []string{args[1]}
		entry = Entry{
			list:     list,
			dataType: "list",
		}
		keyStore[args[0]] = entry
		length = len(entry.list)
	}
	return fmt.Sprintf(":%d\r\n", length)
}
