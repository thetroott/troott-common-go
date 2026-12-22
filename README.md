# Troott Common Go

Shared Go library for Troott backends: JWT auth, message brokers, crypto, Gin helpers, Mongo/Redis, and utilities.

Module: [`github.com/thetroott/troott-common-go`](https://github.com/thetroott/troott-common-go)

License: MIT

This module has **no `main` package**. Public packages stay at the module root so consumers import them directly. Do not move them under `internal/`.

## Quick start

Requirements: Go **1.26+**.

```bash
go get github.com/thetroott/troott-common-go
```

Pin a tag in production:

```bash
go get github.com/thetroott/troott-common-go@v1.0.0
```

Local development from a sibling API repo (`troott-api` already does this):

```go
replace github.com/thetroott/troott-common-go => ../troott-common-go
```

```bash
go test ./...
go build ./...
```

## Commands

| Command | Description |
| --- | --- |
| `go test ./...` | Run package tests |
| `go build ./...` | Compile all packages |
| `go vet ./...` | Static analysis |

## Packages

| Package | Responsibility | Key exports |
| --- | --- | --- |
| `auth` | JWT verification, API-key fallback, permission checks | `VerifyJWT`, `Protect`, `Permit` |
| `broker/nats` | NATS Streaming publish/listen + subject catalogs | `NewPublisher`, `NewListener`, `Subjects`, `STGSubjects`, `DEVSubjects` |
| `broker/rabbitmq` | RabbitMQ produce/consume + exchange catalogs | `NewProducer`, `NewConsumer`, `Exchanges`, `STGSExchanges`, `DEVExchanges` |
| `broker/kafka` | Kafka produce/consume + topic catalogs | `NewProducer`, `NewConsumer`, `Topics`, `STGTopics`, `DEVTopics` |
| `crypto` | Password-derived encryption helpers | `DeriveKeyFromPassword`, `EncryptAESGCM`, `DecryptAESGCM`, `EncryptAESGCM2`, `DecryptAESGCM2` |
| `middleware` | Gin helpers, Redis, MongoDB, roles | `AsyncHandler`, `Protect`, `Permit`, `ConnectDB`, `ConnectRedis`, `Authorize`, `GetRoles` |
| `random` | Cryptographically secure generators | `RandomCode`, `RandomAlpha`, `RandomNum` |
| `types` | Shared DTOs, enums, constants | `VerifyJWTDTO`, `PermitOptions`, `RedisConnOptions` |
| `utils` | String, array, date, encoding, Mongo ID helpers | `Slugit`, `ToMongoID`, `FormatDate`, `UIID`, `SentComp`, `BoolVal`, `ToJSON`, `FromJSON`, `ToJSONArray`, `MongoHostAndDB` |

## Layout

```text
auth/
broker/nats/
broker/rabbitmq/
broker/kafka/
crypto/
middleware/
random/
tests/
types/
utils/
go.mod
```

Direct dependencies (via `go get`): Gin, `jwt/v5`, UUID, NATS Streaming, AMQP, franz-go, Redis, Mongo driver, `golang.org/x/crypto`.

## Broker catalogs

Names use the `troott.<env>.…` prefix.

| Catalog | Environment | Example |
| --- | --- | --- |
| `rabbitmq.Exchanges` | prod | `troott.prod.notify.email` |
| `rabbitmq.STGSExchanges` | staging | `troott.staging.notify.sms` |
| `rabbitmq.DEVExchanges` | dev | `troott.dev.welcome.email` |
| `nats.Subjects` | prod | `troott.prod.user.created` |
| `nats.STGSubjects` | staging | `troott.staging.user.updated` |
| `nats.DEVSubjects` | development | `troott.development.compliance.updated` |
| `kafka.Topics` | prod | `troott.prod.event.ingested` |
| `kafka.STGTopics` | staging | `troott.staging.invoice.paid` |
| `kafka.DEVTopics` | dev | `troott.dev.payment.succeeded` |

RabbitMQ fields include `NotifyEmail`, `NotifySMS`, `WelcomeEmail`, `SendOTPEmail`, `SendOTPSMS`, `ComplianceUpdated`, `EmailSent`, `SMSSent`, `NotifyCreate`, `NotifyRead`.

NATS fields include user, notification, audit, KYC, asset, bank, coin, and language events plus `ComplianceUpdated`.

## Usage

### Utils, crypto, RabbitMQ producer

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

### Gin + JWT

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
	_ = middleware.GetModel(db, "users")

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
consumer := rabbitmq.NewConsumer(
	channel,
	rabbitmq.DEVExchanges.NotifyEmail,
	"troott.dev.notify.email.queue",
	"notify.email",
	func(ctx context.Context, data map[string]any, msg amqp.Delivery) error {
		return nil // ack
	},
)
return consumer.Listen(ctx)
```

### NATS Streaming listener

```go
listener := commonnats.NewListener(
	client,
	commonnats.DEVSubjects.UserCreated,
	"troott-user-created",
	func(data map[string]any, msg *stan.Msg) error {
		return nil
	},
)
return listener.Listen()
```

### Auth without Gin

```go
result := auth.VerifyJWT(types.VerifyJWTDTO{
	Token:    token,
	Secret:   secret,
	IsAPIKey: false,
})
```

## Design notes

- RabbitMQ: durable direct exchanges, persistent messages, manual ack.
- NATS: Streaming (`stan.go`), not core NATS JetStream.
- `crypto.EncryptAESGCM` keeps a legacy AES-CBC wire format for existing ciphertext.
- `crypto.EncryptAESGCM2` is real AES-GCM; use it for new data.
- Fallible helpers return `error`; callers must handle it.
- Randomness uses `crypto/rand`.
- `middleware.Protect` / `Permit` wrap the same helpers as `auth.Protect` / `Permit`.

## Versioning

Use semantic tags (`v1.0.0`, …). The GitHub URL and the `module` path in `go.mod` must stay aligned.

Release process: [`.docs/publish.md`](.docs/publish.md) (tagging, `pkg.go.dev`).

## Related repos

`troott-api` is the primary consumer (`replace => ../troott-common-go`). Do not put Troott product HTTP routes or SPA code in this module.
