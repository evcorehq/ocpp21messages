# vatnumbervalidation

```go
import "github.com/evcorehq/ocpp21messages/vatnumbervalidation"
```

Package vatnumbervalidation implements the OCPP 2.1 VatNumberValidation message
(Part 2, Messages, section 1.91): VatNumberValidationRequest and
VatNumberValidationResponse.

The request goes from the Charging Station to the CSMS. It asks whether a VAT
number is valid.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
vatNumber, err := types.NewString20("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := vatnumbervalidation.NewRequest(
    vatnumbervalidation.RequestFields{
        VatNumber:  vatNumber,
        EvseId:     nil,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("vatNumber:", request.VatNumber())
```

Output:

```text
vatNumber: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `VatNumber` | `types.String20` | VatNumber is vatNumber, string\[0..20\], 1..1. Spec: "Required. VAT number to check." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. EVSE id for which check is done" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `VatNumber` | `types.String20` | VatNumber is vatNumber, string\[0..20\], 1..1. Spec: "Required. VAT number that was requested." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. EVSE id for which check was requested." |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Result of operation." |
| `Company` | `*types.AddressType` | Company is company, [types.AddressType], 0..1. Spec: "Optional. Company address associated with vatNumber." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Additional info on status" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#Request) | Request is the OCPP 2.1 VatNumberValidationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#NewRequest) | NewRequest returns the VatNumberValidationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#RequestFields) | RequestFields holds the fields of a VatNumberValidationRequest message (section 1.91.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#Response) | Response is the OCPP 2.1 VatNumberValidationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#NewResponse) | NewResponse returns the VatNumberValidationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation#ResponseFields) | ResponseFields holds the fields of a VatNumberValidationResponse message (section 1.91.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/vatnumbervalidation).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.AddressType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#AddressType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
