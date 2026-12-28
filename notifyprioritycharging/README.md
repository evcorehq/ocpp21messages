# notifyprioritycharging

```go
import "github.com/evcorehq/ocpp21messages/notifyprioritycharging"
```

Package notifyprioritycharging implements the OCPP 2.1 NotifyPriorityCharging
message (Part 2, Messages, section 1.55): NotifyPriorityChargingRequest and
NotifyPriorityChargingResponse.

The request goes from the Charging Station to the CSMS. It reports that priority
charging starts or stops.

NotifyPriorityChargingRequest (section 1.55.1): "(2.1) Message sent by Charging
Station to notify CSMS that it has switched to the priority charging profile,
that allows for the maximum possible current or power under current
circumstances. Message contains a transactionId, because it only applies to the
transaction in progress."

NotifyPriorityChargingResponse (section 1.55.2): "(2.1) This response message
has an empty body."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

request := notifyprioritycharging.NewRequest(
    notifyprioritycharging.RequestFields{
        TransactionId: transactionId,
        Activated:     true,
        CustomData:    nil,
    },
)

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
| `Activated` | `bool` | Activated is activated, boolean, 1..1. Spec: "Required. True if priority charging was activated. False if it has stopped using the priority charging profile." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#Request) | Request is the OCPP 2.1 NotifyPriorityChargingRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#NewRequest) | NewRequest returns the NotifyPriorityChargingRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#RequestFields) | RequestFields holds the fields of a NotifyPriorityChargingRequest message (section 1.55.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#Response) | Response is the OCPP 2.1 NotifyPriorityChargingResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#NewResponse) | NewResponse returns the NotifyPriorityChargingResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging#ResponseFields) | ResponseFields holds the fields of a NotifyPriorityChargingResponse message (section 1.55.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyprioritycharging).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
