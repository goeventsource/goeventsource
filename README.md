# goeventsource

**Composable building blocks for event-sourced domains in Go.** This module defines the **contracts** (`Store`, `Repository`, `Snapshotter`, `Projector`, codecs, events) that your application and **extension modules** (in-memory storage, PostgreSQL, OpenTelemetry wrappers, etc.) all share.

It is intentionally **not** a framework: you bring your aggregate types and choose which satellite modules to depend on.

## Install

```bash
go get github.com/goeventsource/goeventsource@latest
```

The root package name matches the module path: **`goeventsource`**.

```go
import "github.com/goeventsource/goeventsource"
```

You may use a shorter import alias in app code if you prefer (for example `ges`).

## What you build on top

| Concept | In `goeventsource` | Implemented by satellites |
|---------|-------------------|---------------------------|
| Persist / stream events | `Store[K]` | `inmemory`, `pgx` |
| Load / save aggregates | `Repository[K, V]` | same |
| Optional faster reads | `Snapshotter[K, V]` | same |
| Side projections | `Projector` | wired via repository options |
| Serialize events & roots | `DomainEventEncodeDecoder`, `RootEncodeDecoder` | your domain + JSON helpers in `goeventsource` |

**This repo does not ship a database driver.** For production or integration tests, add [`github.com/goeventsource/pgx`](../pgx/README.md) or [`github.com/goeventsource/inmemory`](../inmemory/README.md).

## Quick start: minimal aggregate

You typically:

1. Pick an ID type (often `uuid.UUID`).
2. Embed `BaseRoot` and implement `Apply` for your domain events.
3. Use `goeventsource.Record` / `goeventsource.NewBase` to drive versioning.

```go
package mydomain

import (
	"github.com/google/uuid"

	"github.com/goeventsource/goeventsource"
)

const OrderAggregateName = goeventsource.Name("order")

type Order struct {
	*goeventsource.BaseRoot[uuid.UUID]
	// ... business fields
}

func (o *Order) Apply(e goeventsource.DomainEvent) {
	// switch on concrete event types implementing goeventsource.DomainEvent
	_ = e
}

// OrderCreated is a domain event type you define (implements goeventsource.DomainEvent).
type OrderCreated struct{ ID uuid.UUID }

func (OrderCreated) DomainEventName() goeventsource.DomainEventName {
	return goeventsource.DomainEventName("order_created")
}

func NewOrder() *Order {
	id := uuid.New()
	o := &Order{BaseRoot: goeventsource.NewBase(id, OrderAggregateName, 0)}
	goeventsource.Record(o, OrderCreated{ID: id})
	return o
}
```

Next, plug a `goeventsource.Repository[uuid.UUID, *Order]` from **`inmemory`** or **`pgx`** (see those READMEs).

## Packages in this module

| Path | Use it for |
|------|------------|
| `github.com/goeventsource/goeventsource` | Production domain and app code: roots, store/repo interfaces, codecs, strategies |
| `.../goeventsourcetest` | Test helpers: `Event` builders, matchers, fake domain events |
| `.../goeventsourcetest/goeventsourcetestintegration` | Shared integration tests and a sample `User` aggregate—reuse when implementing a new `Store` |
| `.../goeventsourcetest/goeventsourcetestmock` | `gomock` mocks of core interfaces |

### Example: JSON codecs for events

```go
codec := goeventsource.NewDomainEventEncodeDecoderWrapper(map[goeventsource.DomainEventName]goeventsource.DomainEventEncodeDecoder{
	MyEvent{}.DomainEventName(): goeventsource.NewJSONDomainEventEncodeDecoder[MyEvent](),
})
```

### Example: reconstructing a root when reading from the store

```go
factory := func(id uuid.UUID, ver goeventsource.Version) *Order {
	return &Order{BaseRoot: goeventsource.NewBase(id, OrderAggregateName, ver)}
}
rootCodec := goeventsource.NewJSONRootEncodeDecoder(factory)
// pass rootCodec into snapshotter / repository setup in your storage module
```

## Wiring checklist (any backend)

1. **ID type** `K` and root type `V` with `V` implementing `goeventsource.Root[K]`.
2. **`FactoryFunc[K, V]`** to rebuild `V` from `(id, version)` when hydrating.
3. **`Store[K]`** from a satellite (or your own implementation of `goeventsource.Store`).
4. **Event codec** covering every `DomainEventName` you persist.
5. **`Repository`** from the same satellite, with optional `Snapshotter` / `Projector` options.

## Tests

```bash
go test ./...
```

## Breaking change: package name

Tagged releases that used `package source` (often imported as `source "github.com/goeventsource/goeventsource"`) must switch to **`package goeventsource`** and the **`goeventsource`** identifier (or your own import alias). Satellite modules follow the same rule: root packages are **`inmemory`**, **`pgx`**, etc., matching their module paths.

## Local workspace

If you are hacking inside [`new_org/`](../README.md), open that folder as the workspace root so `go.work` resolves unreleased versions.
