# heartbeat

```go
import "github.com/evcorehq/ocpp21messages/heartbeat"
```

Package heartbeat implements the OCPP 2.1 Heartbeat message (Part 2, Messages,
section 1.40): HeartbeatRequest and HeartbeatResponse.

The request goes from the Charging Station to the CSMS. It shows that the
station is alive, and asks for the current time.

HeartbeatRequest (section 1.40.1): "This contains the field definition of the
HeartbeatRequest PDU sent by the Charging Station to the CSMS. No fields are
defined."

HeartbeatResponse (section 1.40.2): "This contains the field definition of the
HeartbeatResponse PDU sent by the CSMS to the Charging Station in response to a
HeartbeatRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request := heartbeat.NewRequest(heartbeat.RequestFields{
    CustomData: nil,
})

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
| `CurrentTime` | `types.DateTime` | CurrentTime is currentTime, dateTime, 1..1. Spec: "Required. Contains the current time of the CSMS." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#Request) | Request is the OCPP 2.1 HeartbeatRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#NewRequest) | NewRequest returns the HeartbeatRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#RequestFields) | RequestFields holds the fields of a HeartbeatRequest message (section 1.40.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#Response) | Response is the OCPP 2.1 HeartbeatResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#NewResponse) | NewResponse returns the HeartbeatResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat#ResponseFields) | ResponseFields holds the fields of a HeartbeatResponse message (section 1.40.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/heartbeat).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
