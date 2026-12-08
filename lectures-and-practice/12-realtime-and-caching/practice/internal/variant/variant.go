package variant

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
)

//go:embed catalog.json
var catalogJSON []byte

type WebSocketMessage struct {
	Name string `json:"name"`
	Text string `json:"text"`
}

type Config struct {
	WebSocket [2]WebSocketMessage `json:"websocket"`
	Route     string              `json:"route"`
	Cards     map[string]string   `json:"cards"`
}

func catalog() map[string]Config {
	var configs map[string]Config
	if err := json.Unmarshal(catalogJSON, &configs); err != nil {
		panic(fmt.Errorf("неверный каталог вариантов: %w", err))
	}
	return configs
}

func Names() []string {
	configs := catalog()
	names := make([]string, 0, len(configs))
	for name := range configs {
		names = append(names, name)
	}
	sort.Strings(names)
	return names
}

func Lookup(name string) (Config, error) {
	if name == "" {
		return Config{
			Route: "/profiles",
			Cards: map[string]string{"42": "Аня", "73": "Борис"},
		}, nil
	}
	config, ok := catalog()[name]
	if !ok {
		return Config{}, fmt.Errorf("неизвестный вариант %q (доступны %s)", name, strings.Join(Names(), ", "))
	}
	return config, nil
}
