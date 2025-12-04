package oauth

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type stateEntry struct {
	createdAt time.Time
}

var (
	stateTTL    = 5 * time.Minute
	stateMux    sync.Mutex
	stateBucket = map[string]stateEntry{}
)

func SetStateTTL(d time.Duration) { stateTTL = d }

func NewState() string {
	b := make([]byte, 16)
	rand.Read(b)
	s := fmt.Sprintf("%x", b)
	stateMux.Lock()
	stateBucket[s] = stateEntry{createdAt: time.Now()}
	stateMux.Unlock()
	return s
}

func ValidateState(s string) bool {
	stateMux.Lock()
	defer stateMux.Unlock()
	e, ok := stateBucket[s]
	if !ok {
		return false
	}
	if time.Since(e.createdAt) > stateTTL {
		delete(stateBucket, s)
		return false
	}
	delete(stateBucket, s)
	return true
}
