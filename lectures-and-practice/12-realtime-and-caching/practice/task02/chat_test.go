package main

import (
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"example.com/realtime-practice/internal/variant"
	"github.com/gorilla/websocket"
)

func TestBusinessVariant(t *testing.T) {
	for _, name := range variant.Names() {
		t.Run(name, func(t *testing.T) {
			config, err := variant.Lookup(name)
			if err != nil {
				t.Fatal(err)
			}
			checkExchange(t, message(config.WebSocket[0]), message(config.WebSocket[1]))
		})
	}
}

func checkExchange(t *testing.T, firstMessage, secondMessage message) {
	t.Helper()
	r := newRoom()
	server := httptest.NewServer(newHandler(r))
	t.Cleanup(server.Close)

	first := dial(t, server.URL)
	second := dial(t, server.URL)
	waitForClients(t, r, 2)

	checkDelivery(t, first, firstMessage, first, second)
	checkDelivery(t, second, secondMessage, first, second)

	if err := second.Close(); err != nil {
		t.Fatal(err)
	}
	waitForClients(t, r, 1)
	checkDelivery(t, first, firstMessage, first)
}

func TestBroadcastSkipsSlowClient(t *testing.T) {
	r := newRoom()
	slow := make(chan message, 1)
	fast := make(chan message, 1)
	r.join(slow)
	r.join(fast)
	t.Cleanup(func() {
		r.leave(slow)
		r.leave(fast)
	})

	slow <- message{Text: "Очередь уже заполнена"}
	want := message{Name: "Аня", Text: "Привет"}
	r.broadcast(want)
	select {
	case got := <-fast:
		if got != want {
			t.Fatalf("быстрый клиент получил %+v, ожидали %+v", got, want)
		}
	default:
		t.Error("быстрый клиент не получил сообщение")
	}
	if got := r.count(); got != 1 {
		t.Errorf("после переполнения очереди осталось клиентов: %d, ожидали 1", got)
	}
}

func dial(t *testing.T, address string) *websocket.Conn {
	t.Helper()
	url := "ws" + strings.TrimPrefix(address, "http") + "/ws"
	conn, resp, err := websocket.DefaultDialer.Dial(url, nil)
	if err != nil {
		if resp != nil {
			t.Fatalf("upgrade /ws: %v, HTTP %d", err, resp.StatusCode)
		}
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

func checkDelivery(t *testing.T, sender *websocket.Conn, want message, receivers ...*websocket.Conn) {
	t.Helper()
	if err := sender.SetWriteDeadline(time.Now().Add(2 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if err := sender.WriteJSON(want); err != nil {
		t.Fatal(err)
	}
	for _, receiver := range receivers {
		if err := receiver.SetReadDeadline(time.Now().Add(2 * time.Second)); err != nil {
			t.Fatal(err)
		}
		var got message
		if err := receiver.ReadJSON(&got); err != nil {
			t.Fatalf("клиент не получил сообщение %+v: %v", want, err)
		}
		if got != want {
			t.Fatalf("клиент получил %+v, ожидали %+v", got, want)
		}
	}
}

func waitForClients(t *testing.T, r *room, want int) {
	t.Helper()
	deadline := time.Now().Add(2 * time.Second)
	for time.Now().Before(deadline) {
		if r.count() == want {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatalf("активные клиенты: %d, ожидали %d", r.count(), want)
}
