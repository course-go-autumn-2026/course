package main

import (
	"encoding/json"
	"net/http/httptest"
	"reflect"
	"testing"

	"example.com/realtime-practice/internal/variant"
)

func TestBusinessVariant(t *testing.T) {
	for _, name := range variant.Names() {
		t.Run(name, func(t *testing.T) {
			config, err := variant.Lookup(name)
			if err != nil {
				t.Fatal(err)
			}
			events := eventsFor(config)
			h := handler(events)
			for _, tc := range []struct {
				cursor string
				want   []event
			}{
				{"42", events},
				{"43", events[1:]},
				{"44", []event{}},
			} {
				resp := httptest.NewRecorder()
				h.ServeHTTP(resp, httptest.NewRequest("GET", "/events?after="+tc.cursor, nil))
				var got []event
				if err := json.Unmarshal(resp.Body.Bytes(), &got); err != nil {
					t.Fatal(err)
				}
				if resp.Code != 200 || !reflect.DeepEqual(got, tc.want) {
					t.Errorf("after=%s: получили HTTP %d и %v, ожидали HTTP 200 и %v", tc.cursor, resp.Code, got, tc.want)
				}
			}
		})
	}
}
