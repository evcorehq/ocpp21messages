# statusnotification

```go
import "github.com/evcorehq/ocpp21messages/statusnotification"
```

Package statusnotification implements the OCPP 2.1 StatusNotification message
(Part 2, Messages, section 1.83): StatusNotificationRequest and
StatusNotificationResponse.

The request goes from the Charging Station to the CSMS. It reports the status of
a connector.

StatusNotificationRequest (section 1.83.1): "This contains the field definition
of the StatusNotificationRequest PDU sent by the Charging Station to the CSMS.
This message might be removed in a future version of OCPP. It will be replaced
by Device Management Monitoring events."

StatusNotificationResponse (section 1.83.2): "This contains the field definition
of StatusNotificationResponse sent by the CSMS to the Charging Station in
response to a StatusNotificationRequest. This message might be removed in a
future version of OCPP. It will be replaced by Device Management Monitoring
events. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    evseIdNumber      = 1
    connectorIdNumber = 1
)

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

evseId, err := types.NewInteger(evseIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

connectorId, err := types.NewInteger(connectorIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := statusnotification.NewRequest(
    statusnotification.RequestFields{
        Timestamp:       timestamp,
        ConnectorStatus: types.ConnectorStatusEnumTypeAvailable,
        EvseId:          evseId,
        ConnectorId:     connectorId,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("timestamp:", request.Timestamp())
fmt.Println("connectorStatus:", request.ConnectorStatus())
fmt.Println("evseId:", request.EvseId())
fmt.Println("connectorId:", request.ConnectorId())
```

Output:

```text
timestamp: 2026-01-02T03:04:05Z
connectorStatus: Available
evseId: 1
connectorId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. The time for which the status is reported." |
| `ConnectorStatus` | `types.ConnectorStatusEnumType` | ConnectorStatus is connectorStatus, [types.ConnectorStatusEnumType], 1..1. Spec: "Required. This contains the current status of the Connector." |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. The id of the EVSE to which the connector belongs for which the the status is reported." |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer, 0 \<= val, 1..1. Spec: "Required. The id of the connector within the EVSE for which the status is reported." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#Request) | Request is the OCPP 2.1 StatusNotificationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#NewRequest) | NewRequest returns the StatusNotificationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#RequestFields) | RequestFields holds the fields of a StatusNotificationRequest message (section 1.83.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#Response) | Response is the OCPP 2.1 StatusNotificationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#NewResponse) | NewResponse returns the StatusNotificationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification#ResponseFields) | ResponseFields holds the fields of a StatusNotificationResponse message (section 1.83.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/statusnotification).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ConnectorStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ConnectorStatusEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
