# clearedcharginglimit

```go
import "github.com/evcorehq/ocpp21messages/clearedcharginglimit"
```

Package clearedcharginglimit implements the OCPP 2.1 ClearedChargingLimit
message (Part 2, Messages, section 1.14): ClearedChargingLimitRequest and
ClearedChargingLimitResponse.

The request goes from the Charging Station to the CSMS. It reports that an
external charging limit no longer applies.

ClearedChargingLimitRequest (section 1.14.1): "This contains the field
definition of the ClearedChargingLimitRequest PDU sent by the Charging Station
to the CSMS."

ClearedChargingLimitResponse (section 1.14.2): "This contains the field
definition of the ClearedChargingLimitResponse PDU sent by the CSMS to the
Charging Station. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
chargingLimitSource, err := types.NewString20("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := clearedcharginglimit.NewRequest(
    clearedcharginglimit.RequestFields{
        ChargingLimitSource: chargingLimitSource,
        EvseId:              nil,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
```

Output:

```text
chargingLimitSource: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ChargingLimitSource` | `types.String20` | ChargingLimitSource is chargingLimitSource, string\[0..20\], 1..1. Spec: "Required. Source of the charging limit. Allowed values defined in Appendix as ChargingLimitSourceEnumStringType." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. EVSE Identifier." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#Request) | Request is the OCPP 2.1 ClearedChargingLimitRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#NewRequest) | NewRequest returns the ClearedChargingLimitRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#RequestFields) | RequestFields holds the fields of a ClearedChargingLimitRequest message (section 1.14.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#Response) | Response is the OCPP 2.1 ClearedChargingLimitResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#NewResponse) | NewResponse returns the ClearedChargingLimitResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit#ResponseFields) | ResponseFields holds the fields of a ClearedChargingLimitResponse message (section 1.14.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearedcharginglimit).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
