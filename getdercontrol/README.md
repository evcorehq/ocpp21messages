# getdercontrol

```go
import "github.com/evcorehq/ocpp21messages/getdercontrol"
```

Package getdercontrol implements the OCPP 2.1 GetDERControl message (Part 2,
Messages, section 1.29): GetDERControlRequest and GetDERControlResponse.

The request goes from the CSMS to the Charging Station. It asks for the DER
controls that the station holds.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    requestIdNumber = 1
)

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := getdercontrol.NewRequest(getdercontrol.RequestFields{
    RequestId:   requestId,
    IsDefault:   nil,
    ControlType: nil,
    ControlId:   nil,
    CustomData:  nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
```

Output:

```text
requestId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. RequestId to be used in ReportDERControlRequest." |
| `IsDefault` | `*bool` | IsDefault is isDefault, boolean, 0..1. Spec: "Optional. True: get a default DER control. False: get a scheduled control." |
| `ControlType` | `*types.DERControlEnumType` | ControlType is controlType, [types.DERControlEnumType], 0..1. Spec: "Optional. Type of control settings to retrieve. Not used when controlId is provided." |
| `ControlId` | `*types.IdentifierString36` | ControlId is controlId, identifierString\[0..36\], 0..1. Spec: "Optional. Id of setting to get. When omitted all settings for controlType are retrieved." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DERControlStatusEnumType` | Status is status, [types.DERControlStatusEnumType], 1..1. Spec: "Required. Result of operation." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status info." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#Request) | Request is the OCPP 2.1 GetDERControlRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#NewRequest) | NewRequest returns the GetDERControlRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#RequestFields) | RequestFields holds the fields of a GetDERControlRequest message (section 1.29.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#Response) | Response is the OCPP 2.1 GetDERControlResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#NewResponse) | NewResponse returns the GetDERControlResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol#ResponseFields) | ResponseFields holds the fields of a GetDERControlResponse message (section 1.29.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdercontrol).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DERControlEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlEnumType
[types.DERControlStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
