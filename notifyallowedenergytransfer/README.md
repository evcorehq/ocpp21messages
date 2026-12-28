# notifyallowedenergytransfer

```go
import "github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer"
```

Package notifyallowedenergytransfer implements the OCPP 2.1
NotifyAllowedEnergyTransfer message (Part 2, Messages, section 1.44):
NotifyAllowedEnergyTransferRequest and NotifyAllowedEnergyTransferResponse.

The request goes from the CSMS to the Charging Station. It updates the energy
transfer modes that the vehicle may use.

NotifyAllowedEnergyTransferRequest (section 1.44.1): "(2.1) Message sent by CSMS
to update the list of authorized energy services, e.g. to allow bidirectional
charging for a charging session that is already in progress. One example is that
the EV has already started a transaction in charging-only mode and meanwhile the
CSMS has found that this EV is authorized by some secondary actor, such as an
aggregating party, to use bidirectional charging. This message is then used to
give the EV the opportunity to change energy service from charging-only to
bidirectional charging. Another example is that the CSMS wishes to change the
active energy service. This is done by updating the list of authorized energy
services and omitting the currently active energy service."

NotifyAllowedEnergyTransferResponse (section 1.44.2): "(2.1) Status of
NotifyAllowedEnergyServicesRequest. Request should normally not be rejected,
unless there are some technical problems."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

allowedEnergyTransfer := types.EnergyTransferModeEnumTypeACsinglephase

request, err := notifyallowedenergytransfer.NewRequest(
    notifyallowedenergytransfer.RequestFields{
        TransactionId: transactionId,
        AllowedEnergyTransfer: []types.EnergyTransferModeEnumType{
            allowedEnergyTransfer,
        },
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("transactionId:", request.TransactionId())
```

Output:

```text
transactionId: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TransactionId` | `types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 1..1. Spec: "Required. The transaction for which the allowed energy transfer is allowed." |
| `AllowedEnergyTransfer` | `[]types.EnergyTransferModeEnumType` | AllowedEnergyTransfer is allowedEnergyTransfer, [types.EnergyTransferModeEnumType], 1..\*. Spec: "Required. Modes of energy transfer that are accepted by CSMS." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.NotifyAllowedEnergyTransferStatusEnumType` | Status is status, [types.NotifyAllowedEnergyTransferStatusEnumType], 1..1. Spec: "Required." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#Request) | Request is the OCPP 2.1 NotifyAllowedEnergyTransferRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#NewRequest) | NewRequest returns the NotifyAllowedEnergyTransferRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#RequestFields) | RequestFields holds the fields of a NotifyAllowedEnergyTransferRequest message (section 1.44.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#Response) | Response is the OCPP 2.1 NotifyAllowedEnergyTransferResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#NewResponse) | NewResponse returns the NotifyAllowedEnergyTransferResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer#ResponseFields) | ResponseFields holds the fields of a NotifyAllowedEnergyTransferResponse message (section 1.44.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyallowedenergytransfer).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.EnergyTransferModeEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EnergyTransferModeEnumType
[types.NotifyAllowedEnergyTransferStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#NotifyAllowedEnergyTransferStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
