# clone

```go
import "github.com/evcorehq/ocpp21messages/internal/clone"
```

Only this module can import this package.

Package clone copies the pointers and slices that a message stores or returns,
so a message never shares memory with the caller. The values of ocpp21types are
immutable, so a shallow copy is enough.

It is internal, so it is not part of the public API.

## Reference

| Name | What it is |
| --- | --- |
| [`Pointer`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/clone#Pointer) | Pointer returns a pointer to a copy of \*value, or nil if value is nil. |
| [`Slice`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/clone#Slice) | Slice returns a copy of values. |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/internal/clone).
This package is part of [`ocpp21messages`](../../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._
