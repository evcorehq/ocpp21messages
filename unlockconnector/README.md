# unlockconnector

```go
import "github.com/evcorehq/ocpp21messages/unlockconnector"
```

Package unlockconnector implements the OCPP 2.1 UnlockConnector message (Part 2,
Messages, section 1.86): UnlockConnectorRequest and UnlockConnectorResponse.

The request goes from the CSMS to the Charging Station. It unlocks a connector.

UnlockConnectorRequest (section 1.86.1): "This contains the field definition of
the UnlockConnectorRequest PDU sent by the CSMS to the Charging Station."

UnlockConnectorResponse (section 1.86.2): "This contains the field definition of
the UnlockConnectorResponse PDU sent by the Charging Station to the CSMS in
response to an UnlockConnectorRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    evseIdNumber      = 1
    connectorIdNumber = 1
)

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

request, err := unlockconnector.NewRequest(unlockconnector.RequestFields{
    EvseId:      evseId,
    ConnectorId: connectorId,
    CustomData:  nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("evseId:", request.EvseId())
fmt.Println("connectorId:", request.ConnectorId())
```

Output:

```text
evseId: 1
connectorId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. This contains the identifier of the EVSE for which a connector needs to be unlocked." |
| `ConnectorId` | `types.Integer` | ConnectorId is connectorId, integer, 0 \<= val, 1..1. Spec: "Required. This contains the identifier of the connector that needs to be unlocked." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UnlockStatusEnumType` | Status is status, [types.UnlockStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station has unlocked the connector." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#Request) | Request is the OCPP 2.1 UnlockConnectorRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#NewRequest) | NewRequest returns the UnlockConnectorRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#RequestFields) | RequestFields holds the fields of an UnlockConnectorRequest message (section 1.86.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#Response) | Response is the OCPP 2.1 UnlockConnectorResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#NewResponse) | NewResponse returns the UnlockConnectorResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector#ResponseFields) | ResponseFields holds the fields of an UnlockConnectorResponse message (section 1.86.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unlockconnector).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.UnlockStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#UnlockStatusEnumType
