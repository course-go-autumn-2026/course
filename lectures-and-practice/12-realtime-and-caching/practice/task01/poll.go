package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"time"

	"example.com/realtime-practice/internal/variant"
)

type event struct {
	ID int `json:"id"`
	variant.WebSocketMessage
}

func eventsFor(config variant.Config) []event {
	return []event{{43, config.WebSocket[0]}, {44, config.WebSocket[1]}}
}

func afterCursor(events []event, after int) []event {
	result := make([]event, 0)
	// TODO: сохраните в result события с ID больше after в исходном порядке.
	return result
}

func handler(events []event) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /events", func(w http.ResponseWriter, r *http.Request) {
		after := 0
		if raw := r.URL.Query().Get("after"); raw != "" {
			var err error
			after, err = strconv.Atoi(raw)
			if err != nil || after < 0 {
				http.Error(w, "invalid after", http.StatusBadRequest)
				return
			}
		}
		w.Header().Set("Content-Type", "application/json")
		if err := json.NewEncoder(w).Encode(afterCursor(events, after)); err != nil {
			log.Print(err)
		}
	})
	return mux
}

func poll(client *http.Client, addr string, after int) (int, error) {
	resp, err := client.Get(fmt.Sprintf("http://%s/events?after=%d", addr, after))
	if err != nil {
		return after, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return after, fmt.Errorf("HTTP %d", resp.StatusCode)
	}
	var events []event
	if err := json.NewDecoder(resp.Body).Decode(&events); err != nil {
		return after, err
	}
	log.Printf("after=%d: %d events", after, len(events))
	for _, e := range events {
		log.Printf("%d %s: %s", e.ID, e.Name, e.Text)
		after = e.ID
	}
	return after, nil
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8082", "HTTP address")
	name := flag.String("variant", "kitchen", "business variant")
	clientMode := flag.Bool("poll", false, "poll server every second")
	flag.Parse()
	if *clientMode {
		client := &http.Client{Timeout: 2 * time.Second}
		after := 42
		for {
			next, err := poll(client, *addr, after)
			if err != nil {
				log.Print(err)
			}
			after = next
			time.Sleep(time.Second)
		}
	}
	config, err := variant.Lookup(*name)
	if err != nil {
		log.Fatal(err)
	}
	server := &http.Server{Addr: *addr, Handler: handler(eventsFor(config)), ReadHeaderTimeout: 5 * time.Second}
	log.Fatal(server.ListenAndServe())
}
