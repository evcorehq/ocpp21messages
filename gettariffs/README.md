# gettariffs

```go
import "github.com/evcorehq/ocpp21messages/gettariffs"
```

Package gettariffs implements the OCPP 2.1 GetTariffs message (Part 2, Messages,
section 1.37): GetTariffsRequest and GetTariffsResponse.

The request goes from the CSMS to the Charging Station. It asks for the tariffs
that are set on the station.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#hdr-Messages)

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

request, err := gettariffs.NewRequest(gettariffs.RequestFields{
    EvseId:     evseId,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("evseId:", request.EvseId())
```

Output:

```text
evseId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. EVSE id to get tariff from. When evseId = 0, this gets tariffs from all EVSEs." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.TariffGetStatusEnumType` | Status is status, [types.TariffGetStatusEnumType], 1..1. Spec: "Required. Status of operation" |
| `TariffAssignments` | `[]types.TariffAssignmentType` | TariffAssignments is tariffAssignments, [types.TariffAssignmentType], 0..\*. Spec: "Optional. Installed default and user-specific tariffs per EVSE" |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Details status information" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#Request) | Request is the OCPP 2.1 GetTariffsRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#NewRequest) | NewRequest returns the GetTariffsRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#RequestFields) | RequestFields holds the fields of a GetTariffsRequest message (section 1.37.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#Response) | Response is the OCPP 2.1 GetTariffsResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#NewResponse) | NewResponse returns the GetTariffsResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs#ResponseFields) | ResponseFields holds the fields of a GetTariffsResponse message (section 1.37.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/gettariffs).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.TariffAssignmentType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffAssignmentType
[types.TariffGetStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffGetStatusEnumType
