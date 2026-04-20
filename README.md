# Pack Calculator


The calculator uses a bottom-up dynamic programming approach to find
the optimal pack combination for any order size.

For each possible unit count from 1 to `order + max_pack_size`, it
computes the minimum number of packs needed to reach exactly that amount.
The first reachable value >= the requested count is taken as the result,
minimising overshoot. If two solutions have equal overshoot, the one with
fewer packs is preferred.

This approach handles large order sizes efficiently without recursion, which avoids stack overflow on large order sizes.

Deployed to lambda: https://8gvyqyt6yf.execute-api.eu-west-1.amazonaws.com

Please don't use extremely large numbers for items count (< 4,000,000) since lambda has limited memory.

## Requirements
* docker
* docker-compose
* make

## API

### `GET /pack`

#### Response
```json
{
  "name": "default",
  "sizes": [250, 500, 1000, 2000, 5000]
}
```

### `POST /pack`

#### Request
```json
{
  "sizes": [250, 500, 1000, 2000, 5000]
}
```

#### Response
```json
{
  "name": "default",
  "sizes": [250, 500, 1000, 2000, 5000]
}
```

### `POST /order`

#### Request
```json
{
  "requestedCount": 4750
}
```

#### Response
```json
{
  "requestedCount": 4750,
  "packs": [
    { "size": 250,  "quantity": 1 },
    { "size": 500,  "quantity": 1 },
    { "size": 2000, "quantity": 2 }
  ]
}
```

## Local Development

For local run use Makefile commands
```bash
make run
```
or use `docker compose`
```bash
docker compose up
```

## Deployment

```bash
AWS_PROFILE="your_profile_or_use_AWS_credetials_vars" make tf-init
AWS_PROFILE="your_profile_or_use_AWS_credetials_vars" make deploy
```

## Project Structure

```
.
├── cmd/
│   └── server/
│       └── main.go           # Entry point — HTTP server or Lambda
├── internal/
│   ├── api/
│   │   ├── api.go            # HTTP handlers
│   │   └── server.go         # HTTP server with graceful shutdown
│   ├── app/
│   │   ├── app.go            # Business logic + pack algorithm
│   │   └── app_test.go       # Unit tests
│   ├── assets/
│   │   ├── assets.go         # go:embed static files
│   │   └── static/
│   │       └── index.html    # UI
│   └── model/
│       └── pack.go           # Domain models
├── terraform/
│   ├── provider.tf
│   ├── variables.tf
│   ├── lambda.tf             # Lambda + IAM
│   ├── api_gateway.tf        # API Gateway HTTP API v2
│   └── outputs.tf
├── Dockerfile
├── docker-compose.yaml
├── Makefile
└── README.md
```
