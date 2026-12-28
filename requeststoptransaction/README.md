# requeststoptransaction

```go
import "github.com/evcorehq/ocpp21messages/requeststoptransaction"
```

Package requeststoptransaction implements the OCPP 2.1 RequestStopTransaction
message (Part 2, Messages, section 1.67): RequestStopTransactionRequest and
RequestStopTransactionResponse.

The request goes from the CSMS to the Charging Station. It asks the station to
stop a transaction.

RequestStopTransactionRequest (section 1.67.1): "This contains the field
definitions of the RequestStopTransactionRequest PDU sent to Charging Station by
CSMS."

RequestStopTransactionResponse (section 1.67.2): "This contains the field
definitions of the RequestStopTransactionResponse PDU sent from Charging Station
to CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

request := requeststoptransaction.NewRequest(
    requeststoptransaction.RequestFields{
        TransactionId: transactionId,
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
| `TransactionId` | `types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 1..1. Spec: "Required. The identifier of the transaction which the Charging Station is requested to stop." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.RequestStartStopStatusEnumType` | Status is status, [types.RequestStartStopStatusEnumType], 1..1. Spec: "Required. Status indicating whether Charging Station accepts the request to stop a transaction." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#Request) | Request is the OCPP 2.1 RequestStopTransactionRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#NewRequest) | NewRequest returns the RequestStopTransactionRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#RequestFields) | RequestFields holds the fields of a RequestStopTransactionRequest message (section 1.67.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#Response) | Response is the OCPP 2.1 RequestStopTransactionResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#NewResponse) | NewResponse returns the RequestStopTransactionResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction#ResponseFields) | ResponseFields holds the fields of a RequestStopTransactionResponse message (section 1.67.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststoptransaction).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.RequestStartStopStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#RequestStartStopStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
