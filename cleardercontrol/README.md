# cleardercontrol

```go
import "github.com/evcorehq/ocpp21messages/cleardercontrol"
```

Package cleardercontrol implements the OCPP 2.1 ClearDERControl message (Part 2,
Messages, section 1.12): ClearDERControlRequest and ClearDERControlResponse.

The request goes from the CSMS to the Charging Station. It removes distributed
energy resource (DER) controls.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := cleardercontrol.NewRequest(cleardercontrol.RequestFields{
    IsDefault:   true,
    ControlType: nil,
    ControlId:   nil,
    CustomData:  nil,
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
| `IsDefault` | `bool` | IsDefault is isDefault, boolean, 1..1. Spec: "Required. True: clearing default DER controls. False: clearing scheduled controls." |
| `ControlType` | `*types.DERControlEnumType` | ControlType is controlType, [types.DERControlEnumType], 0..1. Spec: "Optional. Name of control settings to clear. Not used when controlId is provided." |
| `ControlId` | `*types.IdentifierString36` | ControlId is controlId, identifierString\[0..36\], 0..1. Spec: "Optional. Id of control setting to clear. When omitted all settings for controlType are cleared." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DERControlStatusEnumType` | Status is status, [types.DERControlStatusEnumType], 1..1. Spec: "Required. Result of operation." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#Request) | Request is the OCPP 2.1 ClearDERControlRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#NewRequest) | NewRequest returns the ClearDERControlRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#RequestFields) | RequestFields holds the fields of a ClearDERControlRequest message (section 1.12.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#Response) | Response is the OCPP 2.1 ClearDERControlResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#NewResponse) | NewResponse returns the ClearDERControlResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol#ResponseFields) | ResponseFields holds the fields of a ClearDERControlResponse message (section 1.12.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardercontrol).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DERControlEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlEnumType
[types.DERControlStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
