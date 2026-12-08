# Вариант 09. Ремонтная мастерская

Приёмка и мастер согласуют этапы ремонта. Можно использовать один [стартовый проект](../../README.md#подготовка-до-занятия) для всех трёх заданий своего варианта. Команды запускайте из каталога с `go.mod`.

## 1. Polling с курсором · 15 минут

Реализуйте фильтр в [task01/poll.go](../../task01/poll.go). После курсора `42` ручка возвращает события `43` («Заказ R-42 принят») и `44` («Диагностика R-42 завершена»). После курсора `44` возвращает `[]`.

```sh
go test ./task01 -run '^TestBusinessVariant$/workshop$'
go run ./task01 -variant workshop
```

В другом терминале запустите `go run ./task01 -poll`. Клиент запрашивает события раз в секунду и продвигает курсор после получения.

## 2. WebSocket-сервер на Go · 15 минут

Заполните два `TODO` в [task02/chat.go](../../task02/chat.go). Тест запускает WebSocket-сервер и подключает двух Go-клиентов.

- Первый клиент отправляет `{"name":"Приёмка","text":"Заказ R-42 принят"}`.
- Второй клиент отправляет `{"name":"Мастер","text":"Диагностика R-42 завершена"}`.

Оба клиента должны получить оба сообщения. После отключения второго первый должен продолжать обмен.

```sh
go test ./task02 -run '^TestBusinessVariant$/workshop$'
```

## 3. Cache-aside на Redis · 15 минут

Доработайте чтение и запись кеша в [task03/cards.go](../../task03/cards.go).

```sh
docker compose up -d --wait redis
go run ./task03 -variant workshop -ttl 5s
```

В другом терминале:

```sh
docker compose exec redis redis-cli DEL practice12:workshop:42
curl -si http://127.0.0.1:8081/inspections/42
curl -si http://127.0.0.1:8081/inspections/42
sleep 6
curl -si http://127.0.0.1:8081/inspections/42
```

Ожидаемый JSON `{"id":"42","name":"Диагностика, верстак №2"}`. Проверьте `MISS → HIT → MISS` и две строки `source read id=42` в логе.
