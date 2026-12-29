package store

type Waiter struct {
	Ch chan string
}

var Waiters = make(map[string][]Waiter)
