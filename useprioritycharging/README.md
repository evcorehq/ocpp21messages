# useprioritycharging

```go
import "github.com/evcorehq/ocpp21messages/useprioritycharging"
```

Package useprioritycharging implements the OCPP 2.1 UsePriorityCharging message
(Part 2, Messages, section 1.90): UsePriorityChargingRequest and
UsePriorityChargingResponse.

The request goes from the CSMS to the Charging Station. It switches a
transaction to priority charging, or back.

UsePriorityChargingRequest (section 1.90.1): "(2.1) Message sent by CSMS to tell
Charging Station to switch to the priority charging profile, that allows for the
maximum possible current or power under current circumstances. Message contains
a transactionId, because it only applies to the transaction in progress."

UsePriorityChargingResponse (section 1.90.2): "(2.1) Status of the
UsePriorityChargingRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

request := useprioritycharging.NewRequest(useprioritycharging.RequestFields{
    TransactionId: transactionId,
    Activate:      true,
    CustomData:    nil,
})

fmt.Println("transactionId:", request.TransactionId())
```

Output:

```text
transactionId: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TransactionId` | `types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 1..1. Spec: "Required. The transaction for which priority charging is requested." |
| `Activate` | `bool` | Activate is activate, boolean, 1..1. Spec: "Required. True to request priority charging. False to request stopping priority charging." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.PriorityChargingStatusEnumType` | Status is status, [types.PriorityChargingStatusEnumType], 1..1. Spec: "Required. Result of the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#Request) | Request is the OCPP 2.1 UsePriorityChargingRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#NewRequest) | NewRequest returns the UsePriorityChargingRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#RequestFields) | RequestFields holds the fields of an UsePriorityChargingRequest message (section 1.90.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#Response) | Response is the OCPP 2.1 UsePriorityChargingResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#NewResponse) | NewResponse returns the UsePriorityChargingResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging#ResponseFields) | ResponseFields holds the fields of an UsePriorityChargingResponse message (section 1.90.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/useprioritycharging).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.PriorityChargingStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#PriorityChargingStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
