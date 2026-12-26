package list

import (
	"fmt"
	"math"
	"strconv"
	"strings"

	"github.com/codecrafters-io/redis-starter-go/store"
)

func LRange(args []string) string {
	if len(args) != 3 {
		return "-ERR LRANGE accepts only 3 arguments\r\n"
	}
	list_key := args[0]
	start, err := strconv.Atoi(args[1])
	if err != nil {
		return "-ERR LRANGE requires numeric indices\r\n"
	}
	end, err := strconv.Atoi(args[2])
	if err != nil {
		return "-ERR LRANGE requires numeric indices\r\n"
	}

	store.Mu.RLock()
	defer store.Mu.RUnlock()

	entry, exists := store.KeyStore[list_key]
	if !exists {
		return "*0\r\n"
	}
	if entry.DataType != "list" {
		return "-ERR LRANGE operation can only be performed on 'list' type object\r\n"
	}

	listLen := len(entry.List)

	// Convert negative indices
	if start < 0 {
		start += listLen
	}
	if end < 0 {
		end += listLen
	}

	// Clamp start to 0
	if start < 0 {
		start = 0
	}

	if start >= listLen || end < 0 || start > end {
		return "*0\r\n"
	}

	if start >= len(entry.List) {
		return "*0\r\n"
	}

	end = int(math.Min(float64(end+1), float64(len(entry.List))))
	slice := entry.List[start:end]

	return RespArrGenerator(slice)
}

func RespArrGenerator(arr []string) string {
	var sb strings.Builder
	sb.WriteString(fmt.Sprintf("*%d\r\n", len(arr)))
	for _, elem := range arr {
		sb.WriteString(fmt.Sprintf("$%d\r\n", len(elem)))
		sb.WriteString(fmt.Sprintf("%s\r\n", elem))
	}
	return sb.String()
}
