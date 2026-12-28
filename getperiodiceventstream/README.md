# getperiodiceventstream

```go
import "github.com/evcorehq/ocpp21messages/getperiodiceventstream"
```

Package getperiodiceventstream implements the OCPP 2.1 GetPeriodicEventStream
message (Part 2, Messages, section 1.35): GetPeriodicEventStreamRequest and
GetPeriodicEventStreamResponse.

The request goes from the CSMS to the Charging Station. It lists the open
periodic event streams.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request := getperiodiceventstream.NewRequest(
    getperiodiceventstream.RequestFields{
        CustomData: nil,
    },
)

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConstantStreamData` | `[]types.ConstantStreamDataType` | ConstantStreamData is constantStreamData, [types.ConstantStreamDataType], 0..\*. Spec: "Optional. List of constant part of streams" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#Request) | Request is the OCPP 2.1 GetPeriodicEventStreamRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#NewRequest) | NewRequest returns the GetPeriodicEventStreamRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#RequestFields) | RequestFields holds the fields of a GetPeriodicEventStreamRequest message (section 1.35.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#Response) | Response is the OCPP 2.1 GetPeriodicEventStreamResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#NewResponse) | NewResponse returns the GetPeriodicEventStreamResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream#ResponseFields) | ResponseFields holds the fields of a GetPeriodicEventStreamResponse message (section 1.35.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getperiodiceventstream).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ConstantStreamDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ConstantStreamDataType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
