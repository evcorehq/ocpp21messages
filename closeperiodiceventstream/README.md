# closeperiodiceventstream

```go
import "github.com/evcorehq/ocpp21messages/closeperiodiceventstream"
```

Package closeperiodiceventstream implements the OCPP 2.1
ClosePeriodicEventStream message (Part 2, Messages, section 1.17):
ClosePeriodicEventStreamRequest and ClosePeriodicEventStreamResponse.

The request goes from the Charging Station to the CSMS. It closes a periodic
event stream.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := closeperiodiceventstream.NewRequest(
    closeperiodiceventstream.RequestFields{
        Id:         idValue,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("id:", request.Id())
```

Output:

```text
id: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Id` | `types.Integer` | Id is id, integer, 0 \<= val, 1..1. Spec: "Required. Id of stream to close." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#Request) | Request is the OCPP 2.1 ClosePeriodicEventStreamRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#NewRequest) | NewRequest returns the ClosePeriodicEventStreamRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#RequestFields) | RequestFields holds the fields of a ClosePeriodicEventStreamRequest message (section 1.17.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#Response) | Response is the OCPP 2.1 ClosePeriodicEventStreamResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#NewResponse) | NewResponse returns the ClosePeriodicEventStreamResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream#ResponseFields) | ResponseFields holds the fields of a ClosePeriodicEventStreamResponse message (section 1.17.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/closeperiodiceventstream).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
