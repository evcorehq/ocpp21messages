# gettransactionstatus

```go
import "github.com/evcorehq/ocpp21messages/gettransactionstatus"
```

Package gettransactionstatus implements the OCPP 2.1 GetTransactionStatus
message (Part 2, Messages, section 1.38): GetTransactionStatusRequest and
GetTransactionStatusResponse.

The request goes from the CSMS to the Charging Station. It asks whether messages
of a transaction are still in the queue.

GetTransactionStatusRequest (section 1.38.1): "With this message, the CSMS can
ask the Charging Station whether it has transaction-related messages waiting to
be delivered to the CSMS. When a transactionId is provided, only messages for a
specific transaction are asked for."

GetTransactionStatusResponse (section 1.38.2): "The response to a
GetTransactionStatusRequest, sent by the Charging Station to the CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request := gettransactionstatus.NewRequest(
    gettransactionstatus.RequestFields{
        TransactionId: nil,
        CustomData:    nil,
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
| `TransactionId` | `*types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 0..1. Spec: "Optional. The Id of the transaction for which the status is requested." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `OngoingIndicator` | `*bool` | OngoingIndicator is ongoingIndicator, boolean, 0..1. Spec: "Optional. Whether the transaction is still ongoing." |
| `MessagesInQueue` | `bool` | MessagesInQueue is messagesInQueue, boolean, 1..1. Spec: "Required. Whether there are still message to be delivered." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#Request) | Request is the OCPP 2.1 GetTransactionStatusRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#NewRequest) | NewRequest returns the GetTransactionStatusRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#RequestFields) | RequestFields holds the fields of a GetTransactionStatusRequest message (section 1.38.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#Response) | Response is the OCPP 2.1 GetTransactionStatusResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#NewResponse) | NewResponse returns the GetTransactionStatusResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus#ResponseFields) | ResponseFields holds the fields of a GetTransactionStatusResponse message (section 1.38.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettransactionstatus).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
