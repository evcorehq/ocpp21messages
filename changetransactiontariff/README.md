# changetransactiontariff

```go
import "github.com/evcorehq/ocpp21messages/changetransactiontariff"
```

Package changetransactiontariff implements the OCPP 2.1 ChangeTransactionTariff
message (Part 2, Messages, section 1.9): ChangeTransactionTariffRequest and
ChangeTransactionTariffResponse.

The request goes from the CSMS to the Charging Station. It changes the tariff of
a running transaction.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
transactionId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

tariffId, err := types.NewString60("example")
if err != nil {
    fmt.Println(err)

    return
}

currency, err := types.NewString3("EUR")
if err != nil {
    fmt.Println(err)

    return
}

tariff, err := types.NewTariffType(types.TariffTypeFields{
    TariffId:         tariffId,
    Currency:         currency,
    ValidFrom:        nil,
    Description:      nil,
    Energy:           nil,
    ChargingTime:     nil,
    IdleTime:         nil,
    FixedFee:         nil,
    MinCost:          nil,
    MaxCost:          nil,
    ReservationTime:  nil,
    ReservationFixed: nil,
    CustomData:       nil,
})
if err != nil {
    fmt.Println(err)

    return
}

request, err := changetransactiontariff.NewRequest(
    changetransactiontariff.RequestFields{
        TransactionId: transactionId,
        Tariff:        tariff,
        CustomData:    nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("transactionId:", request.TransactionId())
fmt.Println("tariff:", request.Tariff())
```

Output:

```text
transactionId: example
tariff: TariffType{tariffId: example, currency: EUR}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TransactionId` | `types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 1..1. Spec: "Required. Transaction id for new tariff." |
| `Tariff` | `types.TariffType` | Tariff is tariff, [types.TariffType], 1..1. Spec: "Required. New tariff to use for transaction." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.TariffChangeStatusEnumType` | Status is status, [types.TariffChangeStatusEnumType], 1..1. Spec: "Required. Status of the operation" |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#Request) | Request is the OCPP 2.1 ChangeTransactionTariffRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#NewRequest) | NewRequest returns the ChangeTransactionTariffRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#RequestFields) | RequestFields holds the fields of a ChangeTransactionTariffRequest message (section 1.9.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#Response) | Response is the OCPP 2.1 ChangeTransactionTariffResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#NewResponse) | NewResponse returns the ChangeTransactionTariffResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff#ResponseFields) | ResponseFields holds the fields of a ChangeTransactionTariffResponse message (section 1.9.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/changetransactiontariff).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.TariffChangeStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffChangeStatusEnumType
[types.TariffType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffType
