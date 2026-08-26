# Troott Common Go

Shared Go utilities and infrastructure helpers for Troott services.

## Installation

```bash
go get github.com/thetroott/troott-common-go
```

During local development from a Troott service repository:

```go
replace github.com/thetroott/troott-common-go => ../troott-common-go
```

## Packages

| Package | Responsibility |
| --- | --- |
| `auth` | JWT verification, API-key fallback, protection, and permission checks |
| `broker/nats` | NATS Streaming publishers, listeners, and environment subject catalogs |
| `broker/rabbitmq` | RabbitMQ producers, consumers, and environment exchange catalogs |
| `crypto` | Password-derived AES-CBC compatibility and authenticated AES-GCM encryption |
| `middleware` | Gin async handlers, authentication helpers, Redis, MongoDB, roles, and authorization |
| `random` | Cryptographically secure code, alphabetic, and numeric generation |
| `types` | Shared DTOs, enums, constants, and response types |
| `utils` | String, array, object, date, base64, URL, Mongo ID, UUID, and word utilities |

## Project Layout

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

This module intentionally has no `main.go`: it is an installable library, not an executable. Go exports identifiers from each package directly, so it does not require an `index.ts` barrel file. Public packages remain at the module root; placing them under `internal/` would prevent external projects from importing them, while a `src/` wrapper adds no value in a Go module.

## Examples

```go
import (
    "github.com/thetroott/troott-common-go/broker/rabbitmq"
    commoncrypto "github.com/thetroott/troott-common-go/crypto"
    "github.com/thetroott/troott-common-go/utils"
)

code := utils.GetCodeFromName("Call of Duty")
encrypted := commoncrypto.EncryptAESGCM2("player data", "secret")

producer := rabbitmq.NewProducer(channel, rabbitmq.DEVExchanges.NotifyEmail, "troott.send.otp.email")
err := producer.Publish(map[string]any{"code": code})
```

## TypeScript Compatibility Map

Go requires exported identifiers to start with an uppercase letter. The original lower-camel-case functions are therefore exported with Go casing.

| TypeScript API | Go API |
| --- | --- |
| `asyncHandler` | `middleware.AsyncHandler` |
| `protect`, `authorize`, `permit` | `middleware.Protect`, `middleware.Authorize`, `middleware.Permit` |
| `Publisher`, `Listener`, `Subjects`, `STGSubjects`, `DEVSubjects` | `nats.Publisher`, `nats.Listener`, and subject catalogs |
| `Producer`, `Consumer`, `Exchanges`, `STGSExchanges`, `DEVExchanges` | `rabbitmq.Producer`, `rabbitmq.Consumer`, and exchange catalogs |
| `Random.randomCode`, `randomAlpha`, `randomNum` | `random.RandomCode`, `random.RandomAlpha`, `random.RandomNum` |
| `AuthService.verifyJWT` | `auth.VerifyJWT` |
| `Encryption.deriveKeyFromPassword` | `crypto.DeriveKeyFromPassword`, `crypto.DeriveKeyFromPasswordWithSalt` |
| `Encryption.encryptAESGCM`, `decryptAESGCM` | `crypto.EncryptAESGCM`, `crypto.DecryptAESGCM` |
| `Encryption.encryptAESGCM2`, `decryptAESGCM2` | `crypto.EncryptAESGCM2`, `crypto.DecryptAESGCM2` |
| `Mongo.toMongoId`, `toMongoId` | `utils.ToMongoID` |
| `Word.sentcomp` | `utils.SentComp` |
| `slugit`, `charLen`, `wordLen`, `capitalize`, `leadingNum`, `getCodeFromName`, `hasSAC` | Equivalent exported functions in `utils` |
| `isObject`, `isString`, `isArray`, `isObjectId`, `isNumber`, `isPos`, `isNeg`, `isZero` | Equivalent exported functions in `utils` |
| `strToArray`, `strToArrayEs6`, `strIncludes`, `strIncludesEs6` | `utils.StrToArray`, `StrToArrayES6`, `StrIncludes`, `StrIncludesES6` |
| `arrayIncludes`, `arrayIncludesEs6`, `listIncludes`, `sortData`, `rearrangeArray` | Equivalent exported functions in `utils` |
| `timeToMinutes`, `rangeFromMinutes`, `dateToWord`, `dateToWordRaw`, `formatDate`, `dateToday` | Equivalent exported functions in `utils` |
| `checkDateFormat`, `checkTimeFormat`, `dateIsToday`, `dateIsYesterday`, `dateIsEqual` | Equivalent exported functions in `utils` |
| `dateIsPast`, `dateIsFuture`, `yesterdayFromDate`, `daysFromDates`, `compareISODate` | Equivalent exported functions in `utils` |
| `getWeeksDates`, `getDatesInRange`, `getWeeksInMonth`, `getDaysFromDates` | Equivalent exported functions in `utils` |
| `firstDayOfMonth`, `lastDayOfMonth`, `formatISO`, `dateFromWeekNumber`, `weekStartDate`, `weekEndDate` | Equivalent exported functions in `utils` |
| `daysOfWeek`, `monthsOfYear` | `utils.DaysOfWeek`, `utils.MonthsOfYear` |
| `isBase64`, `validateBase64`, `getBase64Mime`, `stringToBase64`, `base64ToString` | Equivalent exported functions in `utils` |
| `convertUrlToBase64`, `urlToBase64` | `utils.ConvertURLToBase64`, `utils.URLToBase64` |
| `isEmptyObject`, `objectToArray`, `arrayToObject`, `arrayToSingleObject`, `enumToArray`, `isJson`, `pickFrom` | Equivalent exported functions in `utils` |
| `generate`, `notDefined`, `isDefined`, `isPrecise`, `hasDecimal`, `toDecimal`, `UIID` | Equivalent exported functions in `utils` |

## Compatibility Decisions

- RabbitMQ remains a durable direct exchange with persistent messages and manual consumer acknowledgements.
- NATS uses NATS Streaming because the source package uses `node-nats-streaming`.
- `EncryptAESGCM` retains the source package's AES-CBC wire format despite its historical name.
- `EncryptAESGCM2` uses a real GCM authentication tag. The source omitted this tag, making reliable authenticated decryption impossible.
- Functions that perform I/O or parse fallible values return Go errors instead of logging and returning `undefined`.
- Random generation uses `crypto/rand` rather than `Math.random`.
