# reset

```go
import "github.com/evcorehq/ocpp21messages/reset"
```

Package reset implements the OCPP 2.1 Reset message (Part 2, Messages, section
1.70): ResetRequest and ResetResponse.

The request goes from the CSMS to the Charging Station. It restarts the station
or one EVSE.

ResetRequest (section 1.70.1): "This contains the field definition of the
ResetRequest PDU sent by the CSMS to the Charging Station."

ResetResponse (section 1.70.2): "This contains the field definition of the
ResetResponse PDU sent by the Charging Station to the CSMS in response to
ResetRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := reset.NewRequest(reset.RequestFields{
    Type:       types.ResetEnumTypeImmediate,
    EvseId:     nil,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("type:", request.Type())
```

Output:

```text
type: Immediate
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Type` | `types.ResetEnumType` | Type is type, [types.ResetEnumType], 1..1. Spec: "Required. This contains the type of reset that the Charging Station or EVSE should perform." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. This contains the ID of a specific EVSE that needs to be reset, instead of the entire Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ResetStatusEnumType` | Status is status, [types.ResetStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station is able to perform the reset." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#Request) | Request is the OCPP 2.1 ResetRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#NewRequest) | NewRequest returns the ResetRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#RequestFields) | RequestFields holds the fields of a ResetRequest message (section 1.70.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#Response) | Response is the OCPP 2.1 ResetResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#NewResponse) | NewResponse returns the ResetResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset#ResponseFields) | ResponseFields holds the fields of a ResetResponse message (section 1.70.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reset).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.ResetEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ResetEnumType
[types.ResetStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ResetStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
