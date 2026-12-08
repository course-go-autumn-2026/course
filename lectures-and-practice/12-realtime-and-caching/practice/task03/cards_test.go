package main

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

const cardTTL = 10 * time.Second
const cardKey = "practice12:profile:42"

type stored struct {
	value     card
	expiresAt time.Time
}

type fakeCache struct {
	now      time.Time
	values   map[string]stored
	readErr  error
	writeErr error
	writes   int
}

func (c *fakeCache) Get(_ context.Context, key string) (card, error) {
	if c.readErr != nil {
		return card{}, c.readErr
	}
	rec, exists := c.values[key]
	if !exists || !c.now.Before(rec.expiresAt) {
		return card{}, redis.Nil
	}
	return rec.value, nil
}

func (c *fakeCache) Set(_ context.Context, key string, p card, ttl time.Duration) error {
	c.writes++
	if c.writeErr != nil {
		return c.writeErr
	}
	c.values[key] = stored{value: p, expiresAt: c.now.Add(ttl)}
	return nil
}

func TestCacheAside(t *testing.T) {
	cache := &fakeCache{values: make(map[string]stored)}
	value := card{ID: "42", Name: "Аня"}
	reads := 0
	handler := cardHandler{cache: cache, ttl: cardTTL, keyPrefix: "practice12:profile:", load: func(_ context.Context, id string) (card, bool, error) {
		reads++
		return value, id == value.ID, nil
	}}
	server := routes("/profiles", handler)

	response := get(server, value.ID)
	assertCard(t, response, value, "MISS")
	if rec, ok := cache.values[cardKey]; !ok || rec.value != value || rec.expiresAt != cache.now.Add(cardTTL) {
		t.Fatalf("после промаха значение должно сохраниться под %q с TTL %s", cardKey, cardTTL)
	}

	response = get(server, value.ID)
	assertCard(t, response, value, "HIT")
	if reads != 1 || cache.writes != 1 {
		t.Fatalf("после попадания: чтения источника=%d, записи кеша=%d, ожидали по одной", reads, cache.writes)
	}

	cache.now = cache.now.Add(cardTTL)
	value.Name = "Анна"
	response = get(server, value.ID)
	assertCard(t, response, value, "MISS")
	if reads != 2 {
		t.Fatalf("после истечения TTL источник прочитали %d раз, ожидали 2", reads)
	}
}

func TestCacheErrorsReturnSource(t *testing.T) {
	unavailable := errors.New("redis unavailable")
	value := card{ID: "42", Name: "Аня"}
	cases := []struct {
		name     string
		readErr  error
		writeErr error
		status   string
	}{
		{name: "Redis read error", readErr: unavailable, status: "BYPASS"},
		{name: "Redis write error after miss", writeErr: unavailable, status: "MISS"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cache := &fakeCache{values: make(map[string]stored), readErr: tc.readErr, writeErr: tc.writeErr}
			reads := 0
			handler := cardHandler{cache: cache, ttl: cardTTL, keyPrefix: "practice12:profile:", load: func(_ context.Context, id string) (card, bool, error) {
				reads++
				return value, id == value.ID, nil
			}}
			assertCard(t, get(routes("/profiles", handler), value.ID), value, tc.status)
			if reads != 1 {
				t.Fatalf("чтения источника: %d, ожидали 1", reads)
			}
			if tc.writeErr != nil && cache.writes != 1 {
				t.Fatal("после MISS ожидается попытка записи в кеш")
			}
		})
	}
}

func TestMissingCardIsNotCached(t *testing.T) {
	cache := &fakeCache{values: make(map[string]stored)}
	handler := cardHandler{cache: cache, ttl: cardTTL, keyPrefix: "practice12:profile:", load: func(context.Context, string) (card, bool, error) {
		return card{}, false, nil
	}}
	response := get(routes("/profiles", handler), "999")
	if response.Code != http.StatusNotFound || cache.writes != 0 {
		t.Fatalf("для неизвестного профиля ожидаются 404 и 0 записей, получили %d и %d", response.Code, cache.writes)
	}
}

func get(handler http.Handler, id string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	handler.ServeHTTP(response, httptest.NewRequest(http.MethodGet, "/profiles/"+id, nil))
	return response
}

func assertCard(t *testing.T, response *httptest.ResponseRecorder, expected card, cacheStatus string) {
	t.Helper()
	if response.Code != http.StatusOK {
		t.Fatalf("HTTP %d, ожидали 200", response.Code)
	}
	if got := response.Header().Get("X-Cache"); got != cacheStatus {
		t.Fatalf("X-Cache=%q, ожидали %q", got, cacheStatus)
	}
	var got card
	if err := json.Unmarshal(response.Body.Bytes(), &got); err != nil {
		t.Fatal(err)
	}
	if got != expected {
		t.Fatalf("профиль %+v, ожидали %+v", got, expected)
	}
}
