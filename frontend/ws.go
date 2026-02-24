package main

import (
	"log"
	"net/http"
	"sync"

	"github.com/gorilla/websocket"
)

// ---- Connection Manager ----

type WSManager struct {
	mu     sync.RWMutex
	byUser map[string]*websocket.Conn
}

var wsManager = NewWSManager()

func NewWSManager() *WSManager {
	return &WSManager{
		byUser: make(map[string]*websocket.Conn),
	}
}

func (m *WSManager) Add(userID string, conn *websocket.Conn) {
	m.mu.Lock()
	defer m.mu.Unlock()
	m.byUser[userID] = conn
}

func (m *WSManager) Remove(userID string) {
	m.mu.Lock()
	defer m.mu.Unlock()
	delete(m.byUser, userID)
}

func (m *WSManager) Get(userID string) (*websocket.Conn, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()
	conn, ok := m.byUser[userID]
	return conn, ok
}

func (m *WSManager) SendToUser(userID string, msg []byte) error {
	conn, ok := m.Get(userID)
	if !ok {
		return nil
	}
	return conn.WriteMessage(websocket.TextMessage, msg)
}

func (m *WSManager) SendToConn(conn *websocket.Conn, msg []byte) error {
	return conn.WriteMessage(websocket.TextMessage, msg)
}

// ---- WebSocket Handler ----

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool { return true },
}

func wsHandler(manager *WSManager) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID := r.URL.Query().Get("userId")
		if userID == "" {
			http.Error(w, "missing userId", http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			log.Println("upgrade error:", err)
			return
		}
		defer conn.Close()

		manager.Add(userID, conn)
		defer manager.Remove(userID)

		log.Println("connected:", userID)

		for {
			// Read loop (required to keep connection alive)
			_, msg, err := conn.ReadMessage()
			if err != nil {
				log.Println("disconnect:", userID)
				return
			}

			// Example echo
			manager.SendToConn(conn, []byte("echo: "+string(msg)))
		}
	}
}
