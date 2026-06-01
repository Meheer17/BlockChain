# Private Blockchain Network (Go + Docker Compose)

This is a private, PoA-style blockchain network with 4 nodes. Each node runs a REST API and a P2P server.

## Run

```bash
docker compose up --build
```

## API examples

Submit a transaction:

```bash
curl -X POST http://localhost:8081/tx \
  -H 'Content-Type: application/json' \
  -d '{"from":"alice","to":"bob","amount":25}'
```

Get the full chain:

```bash
curl http://localhost:8082/chain
```

Get a single block:

```bash
curl http://localhost:8083/block/1
```

Check mempool:

```bash
curl http://localhost:8084/mempool
```
