# costupdated

```go
import "github.com/evcorehq/ocpp21messages/costupdated"
```

Package costupdated implements the OCPP 2.1 CostUpdated message (Part 2,
Messages, section 1.18): CostUpdatedRequest and CostUpdatedResponse.

The request goes from the CSMS to the Charging Station. It gives the running
cost of a transaction.

CostUpdatedRequest (section 1.18.1): "This contains the field definition of the
CostUpdatedRequest PDU sent by the CSMS to the Charging Station. With this
request the CSMS can send the current cost of a transaction to a Charging
Station."

CostUpdatedResponse (section 1.18.2): "This contains the field definition of the
CostUpdatedResponse PDU sent by the Charging Station to the CSMS in response to
CostUpdatedRequest. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
totalCost, err := types.NewDecimal("1")
if err != nil {
    fmt.Println(err)

    return
}

transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := costupdated.NewRequest(costupdated.RequestFields{
    TotalCost:     totalCost,
    TransactionId: transactionId,
    CustomData:    nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("totalCost:", request.TotalCost())
fmt.Println("transactionId:", request.TransactionId())
```

Output:

```text
totalCost: 1
transactionId: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TotalCost` | `types.Decimal` | TotalCost is totalCost, decimal, 1..1. Spec: "Required. Current total cost, based on the information known by the CSMS, of the transaction including taxes. In the currency configured with the configuration Variable: \[Currency\]" |
| `TransactionId` | `types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 1..1. Spec: "Required. Transaction Id of the transaction the current cost are asked for." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#Request) | Request is the OCPP 2.1 CostUpdatedRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#NewRequest) | NewRequest returns the CostUpdatedRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#RequestFields) | RequestFields holds the fields of a CostUpdatedRequest message (section 1.18.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#Response) | Response is the OCPP 2.1 CostUpdatedResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#NewResponse) | NewResponse returns the CostUpdatedResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated#ResponseFields) | ResponseFields holds the fields of a CostUpdatedResponse message (section 1.18.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/costupdated).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
