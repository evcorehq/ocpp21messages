# setdefaulttariff

```go
import "github.com/evcorehq/ocpp21messages/setdefaulttariff"
```

Package setdefaulttariff implements the OCPP 2.1 SetDefaultTariff message (Part
2, Messages, section 1.74): SetDefaultTariffRequest and
SetDefaultTariffResponse.

The request goes from the CSMS to the Charging Station. It sets the default
tariff of an EVSE.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    evseIdNumber = 1
)

evseId, err := types.NewInteger(evseIdNumber)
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

request, err := setdefaulttariff.NewRequest(setdefaulttariff.RequestFields{
    EvseId:     evseId,
    Tariff:     tariff,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("evseId:", request.EvseId())
fmt.Println("tariff:", request.Tariff())
```

Output:

```text
evseId: 1
tariff: TariffType{tariffId: example, currency: EUR}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. EVSE that tariff applies to. When evseId = 0, then tarriff applies to all EVSEs." |
| `Tariff` | `types.TariffType` | Tariff is tariff, [types.TariffType], 1..1. Spec: "Required. Tariff structure." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.TariffSetStatusEnumType` | Status is status, [types.TariffSetStatusEnumType], 1..1. Spec: "Required." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed info on status" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#Request) | Request is the OCPP 2.1 SetDefaultTariffRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#NewRequest) | NewRequest returns the SetDefaultTariffRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#RequestFields) | RequestFields holds the fields of a SetDefaultTariffRequest message (section 1.74.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#Response) | Response is the OCPP 2.1 SetDefaultTariffResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#NewResponse) | NewResponse returns the SetDefaultTariffResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff#ResponseFields) | ResponseFields holds the fields of a SetDefaultTariffResponse message (section 1.74.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdefaulttariff).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.TariffSetStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffSetStatusEnumType
[types.TariffType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffType
