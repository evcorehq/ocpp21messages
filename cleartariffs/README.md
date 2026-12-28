# cleartariffs

```go
import "github.com/evcorehq/ocpp21messages/cleartariffs"
```

Package cleartariffs implements the OCPP 2.1 ClearTariffs message (Part 2,
Messages, section 1.15): ClearTariffsRequest and ClearTariffsResponse.

The request goes from the CSMS to the Charging Station. It removes the tariffs
that are set on the station.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := cleartariffs.NewRequest(cleartariffs.RequestFields{
    TariffIds:  nil,
    EvseId:     nil,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TariffIds` | `[]types.String60` | TariffIds is tariffIds, string\[0..60\], 0..\*. Spec: "Optional. List of tariff Ids to clear. When absent clears all tariffs at evseId." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. When present only clear tariffs matching tariffIds at EVSE evseId." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ClearTariffsResult` | `[]types.ClearTariffsResultType` | ClearTariffsResult is clearTariffsResult, [types.ClearTariffsResultType], 1..\*. Spec: "Required. Result per tariff." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#Request) | Request is the OCPP 2.1 ClearTariffsRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#NewRequest) | NewRequest returns the ClearTariffsRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#RequestFields) | RequestFields holds the fields of a ClearTariffsRequest message (section 1.15.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#Response) | Response is the OCPP 2.1 ClearTariffsResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#NewResponse) | NewResponse returns the ClearTariffsResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs#ResponseFields) | ResponseFields holds the fields of a ClearTariffsResponse message (section 1.15.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleartariffs).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ClearTariffsResultType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ClearTariffsResultType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
