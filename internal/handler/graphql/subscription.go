package graphql

import (
	"sync"
)

type SubscriptionManager struct {
	mu          sync.RWMutex
	subscribers map[string]map[string]chan interface{}
}

func NewSubscriptionManager() *SubscriptionManager {
	return &SubscriptionManager{
		subscribers: make(map[string]map[string]chan interface{}),
	}
}

func (sm *SubscriptionManager) Subscribe(postID string, clientID string) chan interface{} {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, ok := sm.subscribers[postID]; !ok {
		sm.subscribers[postID] = make(map[string]chan interface{})
	}

	ch := make(chan interface{}, 10)
	sm.subscribers[postID][clientID] = ch
	return ch
}

func (sm *SubscriptionManager) Unsubscribe(postID string, clientID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if clients, ok := sm.subscribers[postID]; ok {
		if ch, ok := clients[clientID]; ok {
			close(ch)
			delete(clients, clientID)
		}
		if len(clients) == 0 {
			delete(sm.subscribers, postID)
		}
	}
}

func (sm *SubscriptionManager) Notify(postID string, data interface{}) {
	sm.mu.RLock()
	clients := make([]chan interface{}, 0)
	if clientsMap, ok := sm.subscribers[postID]; ok {
		for _, ch := range clientsMap {
			clients = append(clients, ch)
		}
	}
	sm.mu.RUnlock()

	for _, ch := range clients {
		select {
		case ch <- data:
		default:
			// Канал заполнен - пропускаем, чтобы не блокировать
		}
	}
}
