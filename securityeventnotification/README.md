# securityeventnotification

```go
import "github.com/evcorehq/ocpp21messages/securityeventnotification"
```

Package securityeventnotification implements the OCPP 2.1
SecurityEventNotification message (Part 2, Messages, section 1.71):
SecurityEventNotificationRequest and SecurityEventNotificationResponse.

The request goes from the Charging Station to the CSMS. It reports a security
event.

SecurityEventNotificationRequest (section 1.71.1): "Sent by the Charging Station
to the CSMS in case of a security event."

SecurityEventNotificationResponse (section 1.71.2): "Sent by the CSMS to the
Charging Station to confirm the receipt of a SecurityEventNotificationRequest
message. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
typ, err := types.NewString50("example")
if err != nil {
    fmt.Println(err)

    return
}

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

request := securityeventnotification.NewRequest(
    securityeventnotification.RequestFields{
        Type:       typ,
        Timestamp:  timestamp,
        TechInfo:   nil,
        CustomData: nil,
    },
)

fmt.Println("type:", request.Type())
fmt.Println("timestamp:", request.Timestamp())
```

Output:

```text
type: example
timestamp: 2026-01-02T03:04:05Z
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Type` | `types.String50` | Type is type, string\[0..50\], 1..1. Spec: "Required. Type of the security event. This value should be taken from the Security events list." |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Date and time at which the event occurred." |
| `TechInfo` | `*types.String255` | TechInfo is techInfo, string\[0..255\], 0..1. Spec: "Optional. Additional information about the occurred security event." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#Request) | Request is the OCPP 2.1 SecurityEventNotificationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#NewRequest) | NewRequest returns the SecurityEventNotificationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#RequestFields) | RequestFields holds the fields of a SecurityEventNotificationRequest message (section 1.71.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#Response) | Response is the OCPP 2.1 SecurityEventNotificationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#NewResponse) | NewResponse returns the SecurityEventNotificationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification#ResponseFields) | ResponseFields holds the fields of a SecurityEventNotificationResponse message (section 1.71.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/securityeventnotification).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
