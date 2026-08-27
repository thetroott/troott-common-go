# Troott Common Go

Shared Go library for Troott backends: auth, brokers, crypto, middleware, and utilities.

Module: [`github.com/thetroott/troott-common-go`](https://github.com/thetroott/troott-common-go)

License: MIT

## Requirements

- Go `1.25+`
- Direct dependencies (pulled by `go get`):
  - `github.com/gin-gonic/gin`
  - `github.com/golang-jwt/jwt/v5`
  - `github.com/google/uuid`
  - `github.com/nats-io/stan.go`
  - `github.com/rabbitmq/amqp091-go`
  - `github.com/redis/go-redis/v9`
  - `go.mongodb.org/mongo-driver`
  - `golang.org/x/crypto`

## Installation

```bash
go get github.com/thetroott/troott-common-go
```

Pin a release tag when consuming from another module:

```bash
go get github.com/thetroott/troott-common-go@v1.0.0
```

Local development (from a sibling Troott backend repo):

```go
// go.mod
replace github.com/thetroott/troott-common-go => ../troott-common-go
```

## Packages

| Package | Responsibility | Key exports |
| --- | --- | --- |
| `auth` | JWT verification, API-key fallback, permission checks | `VerifyJWT`, `Protect`, `Permit` |
| `broker/nats` | NATS Streaming publish/listen + subject catalogs | `NewPublisher`, `NewListener`, `Subjects`, `STGSubjects`, `DEVSubjects` |
| `broker/rabbitmq` | RabbitMQ produce/consume + exchange catalogs | `NewProducer`, `NewConsumer`, `Exchanges`, `STGSExchanges`, `DEVExchanges` |
| `crypto` | Password-derived encryption helpers | `DeriveKeyFromPassword`, `EncryptAESGCM`, `DecryptAESGCM`, `EncryptAESGCM2`, `DecryptAESGCM2` |
| `middleware` | Gin helpers, Redis, MongoDB, roles | `AsyncHandler`, `Protect`, `Permit`, `ConnectDB`, `ConnectRedis`, `Authorize`, `GetRoles` |
| `random` | Cryptographically secure generators | `RandomCode`, `RandomAlpha`, `RandomNum` |
| `types` | Shared DTOs, enums, constants | `VerifyJWTDTO`, `PermitOptions`, `RedisConnOptions`, sync/date enums |
| `utils` | String, array, date, encoding, Mongo ID helpers | `Slugit`, `ToMongoID`, `FormatDate`, `UIID`, `SentComp`, … |

## Layout

```text
troott-common-go/
├── auth/
├── broker/
│   ├── nats/
│   └── rabbitmq/
├── crypto/
├── middleware/
├── random/
├── tests/
├── types/
├── utils/
├── go.mod
└── README.md
```

This module has no `main` package. Public packages live at the module root so consumers can import them directly. Do not move them under `internal/`.

## Broker catalogs

Exchange and subject names use the `troott.<env>.…` prefix.

| Catalog | Environments | Example |
| --- | --- | --- |
| `rabbitmq.Exchanges` | `prod` | `troott.prod.notify.email` |
| `rabbitmq.STGSExchanges` | `staging` | `troott.staging.notify.sms` |
| `rabbitmq.DEVExchanges` | `dev` | `troott.dev.welcome.email` |
| `nats.Subjects` | `prod` | `troott.prod.user.created` |
| `nats.STGSubjects` | `staging` | `troott.staging.user.updated` |
| `nats.DEVSubjects` | `development` | `troott.development.compliance.updated` |

RabbitMQ fields include `NotifyEmail`, `NotifySMS`, `WelcomeEmail`, `SendOTPEmail`, `SendOTPSMS`, `ComplianceUpdated`, `EmailSent`, `SMSSent`, `NotifyCreate`, `NotifyRead`.

NATS fields include user/notification/audit/KYC/asset/bank/coin/language events plus `ComplianceUpdated`.

## Usage

### Utils + crypto + RabbitMQ producer

```go
package main

import (
	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/thetroott/troott-common-go/broker/rabbitmq"
	commoncrypto "github.com/thetroott/troott-common-go/crypto"
	"github.com/thetroott/troott-common-go/utils"
)

func publishOTP(channel *amqp.Channel) error {
	code := utils.GetCodeFromName("Troott")
	_ = commoncrypto.EncryptAESGCM2("sensitive payload", "secret")

	producer := rabbitmq.NewProducer(
		channel,
		rabbitmq.DEVExchanges.NotifyEmail,
		"troott.send.otp.email",
	)
	return producer.Publish(map[string]any{"code": code})
}
```

### Gin middleware + JWT protect

```go
package httpapi

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/thetroott/troott-common-go/middleware"
	"github.com/thetroott/troott-common-go/types"
)

func Register(r *gin.Engine, jwtSecret string) {
	r.GET("/health", middleware.AsyncHandler(func(c *gin.Context) error {
		c.JSON(http.StatusOK, gin.H{"ok": true})
		return nil
	}))

	r.GET("/me", middleware.AsyncHandler(func(c *gin.Context) error {
		token := strings.TrimPrefix(c.GetHeader("Authorization"), "Bearer ")
		result := middleware.Protect(token, jwtSecret)
		if result.Error {
			c.JSON(http.StatusUnauthorized, gin.H{"error": true})
			return nil
		}
		c.JSON(http.StatusOK, gin.H{"data": result.Data})
		return nil
	}))
}

func canPublish(userType string, permissions []types.UserPermission) bool {
	return middleware.Permit(types.PermitOptions{
		Group:           "content",
		Actions:         []string{"publish"},
		Roles:           []string{"admin", "editor"},
		UserType:        userType,
		UserPermissions: permissions,
	})
}
```

### MongoDB + Redis

```go
package infra

import (
	"context"
	"time"

	"github.com/thetroott/troott-common-go/middleware"
	"github.com/thetroott/troott-common-go/types"
)

func Connect(ctx context.Context) error {
	db, err := middleware.ConnectDB(ctx, middleware.MongoOptions{
		AuthType: "development",
		URI:      "mongodb://localhost:27017",
		Database: "troott",
	})
	if err != nil {
		return err
	}
	users := middleware.GetModel(db, "users")
	_ = users

	cache, err := middleware.ConnectRedis(ctx, types.RedisConnOptions{
		Host: "127.0.0.1",
		Port: 6379,
	})
	if err != nil {
		return err
	}
	defer cache.Close()

	return cache.KeepData(ctx, types.RedisData{Key: "boot", Value: true}, time.Minute)
}
```

### RabbitMQ consumer

```go
package workers

import (
	"context"

	amqp "github.com/rabbitmq/amqp091-go"

	"github.com/thetroott/troott-common-go/broker/rabbitmq"
)

func ListenEmail(ctx context.Context, channel *amqp.Channel) error {
	consumer := rabbitmq.NewConsumer(
		channel,
		rabbitmq.DEVExchanges.NotifyEmail,
		"troott.dev.notify.email.queue",
		"notify.email",
		func(ctx context.Context, data map[string]any, msg amqp.Delivery) error {
			// handle payload; return nil to ack
			_ = data
			return nil
		},
	)
	return consumer.Listen(ctx)
}
```

### NATS Streaming listener

```go
package workers

import (
	stan "github.com/nats-io/stan.go"

	commonnats "github.com/thetroott/troott-common-go/broker/nats"
)

func ListenUsers(client stan.Conn) (stan.Subscription, error) {
	listener := commonnats.NewListener(
		client,
		commonnats.DEVSubjects.UserCreated,
		"troott-user-created",
		func(data map[string]any, msg *stan.Msg) error {
			_ = data
			return nil // ack on nil error
		},
	)
	return listener.Listen()
}
```

### Auth package (non-Gin)

```go
import (
	"github.com/thetroott/troott-common-go/auth"
	"github.com/thetroott/troott-common-go/types"
)

result := auth.VerifyJWT(types.VerifyJWTDTO{
	Token:    token,
	Secret:   secret,
	IsAPIKey: false,
})
```

## Design notes

- RabbitMQ uses durable direct exchanges, persistent messages, and manual consumer acknowledgements.
- NATS integration targets NATS Streaming (`stan.go`).
- `crypto.EncryptAESGCM` keeps a legacy AES-CBC wire format for compatibility with existing ciphertext.
- `crypto.EncryptAESGCM2` uses real AES-GCM with an authentication tag — prefer this for new data.
- Fallible helpers return Go `error` values; callers must handle them.
- Random generation uses `crypto/rand`.
- `middleware.Protect` / `Permit` wrap the same helpers as `auth.Protect` / `Permit`.
- Broker catalogs use the `troott.<env>.…` prefix.

## Development

```bash
go test ./...
go build ./...
```

## Versioning and publishing

Use semantic version tags (`v1.0.0`, `v1.1.0`, …). The GitHub repository URL and the `module` path in `go.mod` must stay aligned.

See [`.docs/publish.md`](.docs/publish.md) for full release, tagging, and `pkg.go.dev` steps.
