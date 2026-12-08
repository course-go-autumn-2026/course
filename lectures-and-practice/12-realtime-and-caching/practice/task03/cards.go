package main

import (
	"context"
	"encoding/json"
	"errors"
	"flag"
	"log"
	"net/http"
	"time"

	"example.com/realtime-practice/internal/variant"
	"github.com/redis/go-redis/v9"
)

type card struct {
	ID   string `json:"id"`
	Name string `json:"name"`
}

type cacheStore interface {
	Get(context.Context, string) (card, error)
	Set(context.Context, string, card, time.Duration) error
}

type redisStore struct {
	client *redis.Client
}

func (s redisStore) Get(ctx context.Context, key string) (card, error) {
	raw, err := s.client.Get(ctx, key).Bytes()
	if err != nil {
		return card{}, err
	}
	var p card
	if err := json.Unmarshal(raw, &p); err != nil {
		return card{}, err
	}
	return p, nil
}

func (s redisStore) Set(ctx context.Context, key string, p card, ttl time.Duration) error {
	raw, err := json.Marshal(p)
	if err != nil {
		return err
	}
	return s.client.Set(ctx, key, raw, ttl).Err()
}

type loadCard func(context.Context, string) (card, bool, error)

type cardHandler struct {
	cache     cacheStore
	load      loadCard
	ttl       time.Duration
	keyPrefix string
}

func (h cardHandler) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	ctx := req.Context()
	id := req.PathValue("id")
	key := h.keyPrefix + id

	// TODO: замените заглушку чтением карточки по key через h.cache.
	cached, cacheErr := card{}, error(redis.Nil)
	if cacheErr == nil {
		writeCard(w, cached, "HIT")
		return
	}

	cacheStatus := "MISS"
	if !errors.Is(cacheErr, redis.Nil) {
		cacheStatus = "BYPASS"
		log.Printf("cache read key=%s: %v", key, cacheErr)
	}

	p, found, err := h.load(ctx, id)
	if err != nil {
		http.Error(w, "card source unavailable", http.StatusServiceUnavailable)
		return
	}
	if !found {
		http.NotFound(w, req)
		return
	}

	if cacheStatus == "MISS" {
		// TODO: вместо nil получите ошибку записи карточки p по key с h.ttl.
		var writeErr error
		if writeErr != nil {
			log.Printf("cache write key=%s: %v", key, writeErr)
		}
	}
	writeCard(w, p, cacheStatus)
}

func writeCard(w http.ResponseWriter, p card, cacheStatus string) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("X-Cache", cacheStatus)
	if err := json.NewEncoder(w).Encode(p); err != nil {
		log.Printf("write card: %v", err)
	}
}

func routes(path string, handler cardHandler) http.Handler {
	mux := http.NewServeMux()
	mux.Handle("GET "+path+"/{id}", handler)
	return mux
}

func fixtureSource(cards map[string]string) loadCard {
	return func(ctx context.Context, id string) (card, bool, error) {
		if err := ctx.Err(); err != nil {
			return card{}, false, err
		}
		log.Printf("source read id=%s", id)
		name, found := cards[id]
		return card{ID: id, Name: name}, found, nil
	}
}

func main() {
	addr := flag.String("addr", "127.0.0.1:8081", "HTTP listen address")
	redisAddr := flag.String("redis-addr", "127.0.0.1:6379", "Redis address")
	ttl := flag.Duration("ttl", 10*time.Second, "cache entry TTL")
	variantName := flag.String("variant", "", "business variant")
	flag.Parse()
	config, err := variant.Lookup(*variantName)
	if err != nil {
		log.Fatal(err)
	}
	if *ttl <= 0 {
		log.Fatal("TTL must be positive")
	}

	client := redis.NewClient(&redis.Options{
		Addr:         *redisAddr,
		DialTimeout:  250 * time.Millisecond,
		ReadTimeout:  250 * time.Millisecond,
		WriteTimeout: 250 * time.Millisecond,
		MaxRetries:   -1,
	})
	prefix := "practice12:profile:"
	if *variantName != "" {
		prefix = "practice12:" + *variantName + ":"
	}
	handler := cardHandler{
		cache:     redisStore{client: client},
		load:      fixtureSource(config.Cards),
		ttl:       *ttl,
		keyPrefix: prefix,
	}
	server := &http.Server{
		Addr:              *addr,
		Handler:           routes(config.Route, handler),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Printf("cards: http://%s%s/42, redis: %s", *addr, config.Route, *redisAddr)
	err = server.ListenAndServe()
	_ = client.Close()
	log.Fatal(err)
}
