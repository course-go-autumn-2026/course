package main

import (
	"flag"
	"log"
	"net/http"
	"strings"
	"sync"
	"time"

	"github.com/gorilla/websocket"
)

type message struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type room struct {
	mu      sync.Mutex
	clients map[chan message]struct{}
}

func newRoom() *room {
	return &room{clients: make(map[chan message]struct{})}
}

func (r *room) join(out chan message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.clients[out] = struct{}{}
	log.Printf("joined, clients=%d", len(r.clients))
}

func (r *room) leave(out chan message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.removeLocked(out)
}

// Вызывается под r.mu. Удаление допускает повторный вызов.
func (r *room) removeLocked(out chan message) {
	if _, exists := r.clients[out]; exists {
		delete(r.clients, out)
		close(out)
		log.Printf("left, clients=%d", len(r.clients))
	}
}

func (r *room) count() int {
	r.mu.Lock()
	defer r.mu.Unlock()
	return len(r.clients)
}

func (r *room) broadcast(msg message) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for out := range r.clients {
		// TODO: положите msg в out через select. Если очередь полна, вызовите r.removeLocked(out).
		_ = out
	}
}

func writeMessages(conn *websocket.Conn, out <-chan message) {
	defer conn.Close()
	for msg := range out {
		if err := conn.SetWriteDeadline(time.Now().Add(5 * time.Second)); err != nil {
			return
		}
		// TODO: отправьте msg через conn.WriteJSON и завершите горутину при ошибке.
		_ = msg
	}
}

// Проверка Origin остаётся стандартной проверкой gorilla/websocket.
var upgrader websocket.Upgrader

func (r *room) handleWebSocket(w http.ResponseWriter, req *http.Request) {
	conn, err := upgrader.Upgrade(w, req, nil)
	if err != nil {
		return
	}
	defer conn.Close()
	conn.SetReadLimit(8 << 10)

	out := make(chan message, 16)
	r.join(out)
	defer r.leave(out)
	go writeMessages(conn, out)

	for {
		var msg message
		if err := conn.ReadJSON(&msg); err != nil {
			return
		}
		msg.Name = strings.TrimSpace(msg.Name)
		msg.Text = strings.TrimSpace(msg.Text)
		if msg.Name != "" && msg.Text != "" {
			r.broadcast(msg)
		}
	}
}

func newHandler(r *room) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /ws", r.handleWebSocket)
	return mux
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8080", "HTTP listen address")
	flag.Parse()
	server := &http.Server{
		Addr:              *addr,
		Handler:           newHandler(newRoom()),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("websocket: ws://%s/ws", *addr)
	log.Fatal(server.ListenAndServe())
}
