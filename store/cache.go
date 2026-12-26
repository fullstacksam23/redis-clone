package store

import (
	"sync"
	"time"
)

type Entry struct {
	Value     string
	List      []string
	DataType  string
	ExpiresAt *time.Time
}

var KeyStore = make(map[string]*Entry)
var Mu sync.RWMutex
var ExpKeys = make(map[string]struct{})
