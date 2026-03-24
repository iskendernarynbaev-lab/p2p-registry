# P2P Registry

## Run

```bash
make docker-up
```

Stop:

```bash
make docker-down
```

Logs:

```bash
make docker-logs
```

Service will be available at `http://localhost:8080`.

## API Examples

```bash
# Зарегистрировать узел
curl -X POST http://localhost:8080/nodes \
  -H "Content-Type: application/json" \
  -d '{"user_id":"@alice:example.com","device_id":"DEVICE1","public_key":"abc123xyz456"}'

# Получить ключи пользователя
curl http://localhost:8080/nodes/%40alice%3Aexample.com
```
