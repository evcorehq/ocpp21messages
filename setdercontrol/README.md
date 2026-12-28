# setdercontrol

```go
import "github.com/evcorehq/ocpp21messages/setdercontrol"
```

Package setdercontrol implements the OCPP 2.1 SetDERControl message (Part 2,
Messages, section 1.75): SetDERControlRequest and SetDERControlResponse.

The request goes from the CSMS to the Charging Station. It sets a DER control.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
controlId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := setdercontrol.NewRequest(setdercontrol.RequestFields{
    IsDefault:         true,
    ControlId:         controlId,
    ControlType:       types.DERControlEnumTypeEnterService,
    Curve:             nil,
    FixedPFAbsorb:     nil,
    FixedPFInject:     nil,
    FixedVar:          nil,
    LimitMaxDischarge: nil,
    FreqDroop:         nil,
    EnterService:      nil,
    Gradient:          nil,
    CustomData:        nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("controlId:", request.ControlId())
fmt.Println("controlType:", request.ControlType())
```

Output:

```text
controlId: example
controlType: EnterService
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `IsDefault` | `bool` | IsDefault is isDefault, boolean, 1..1. Spec: "Required. True if this is a default DER control" |
| `ControlId` | `types.IdentifierString36` | ControlId is controlId, identifierString\[0..36\], 1..1. Spec: "Required. Unique id of this control, e.g. UUID" |
| `ControlType` | `types.DERControlEnumType` | ControlType is controlType, [types.DERControlEnumType], 1..1. Spec: "Required. Type of control. Determines which setting field below is used." |
| `Curve` | `*types.DERCurveType` | Curve is curve, [types.DERCurveType], 0..1. Spec: "Optional. Voltage/Frequency/Active/Reactive curve" |
| `FixedPFAbsorb` | `*types.FixedPFType` | FixedPFAbsorb is fixedPFAbsorb, [types.FixedPFType], 0..1. Spec: "Optional. Fixed power factor setpoint when absorbing active power" |
| `FixedPFInject` | `*types.FixedPFType` | FixedPFInject is fixedPFInject, [types.FixedPFType], 0..1. Spec: "Optional. Fixed power factor setpoint when injecting active power" |
| `FixedVar` | `*types.FixedVarType` | FixedVar is fixedVar, [types.FixedVarType], 0..1. Spec: "Optional. Fixed reactive power" |
| `LimitMaxDischarge` | `*types.LimitMaxDischargeType` | LimitMaxDischarge is limitMaxDischarge, [types.LimitMaxDischargeType], 0..1. Spec: "Optional. Limit maximum discharge as percentage of rated capability" |
| `FreqDroop` | `*types.FreqDroopType` | FreqDroop is freqDroop, [types.FreqDroopType], 0..1. Spec: "Optional. Frequency-Watt parameterized mode" |
| `EnterService` | `*types.EnterServiceType` | EnterService is enterService, [types.EnterServiceType], 0..1. Spec: "Optional. Enter service after trip parameters (default control only)" |
| `Gradient` | `*types.GradientType` | Gradient is gradient, [types.GradientType], 0..1. Spec: "Optional. Gradient (default ramp rate) settings (default control only)" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DERControlStatusEnumType` | Status is status, [types.DERControlStatusEnumType], 1..1. Spec: "Required. Result of operation." |
| `SupersededIds` | `[]types.IdentifierString36` | SupersededIds is supersededIds, identifierString\[0..36\], 0..24. Spec: "Optional. List of controlIds that are superseded as a result of setting this control." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Additional details on status" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#Request) | Request is the OCPP 2.1 SetDERControlRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#NewRequest) | NewRequest returns the SetDERControlRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#RequestFields) | RequestFields holds the fields of a SetDERControlRequest message (section 1.75.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#Response) | Response is the OCPP 2.1 SetDERControlResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#NewResponse) | NewResponse returns the SetDERControlResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol#ResponseFields) | ResponseFields holds the fields of a SetDERControlResponse message (section 1.75.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdercontrol).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DERControlEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlEnumType
[types.DERControlStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlStatusEnumType
[types.DERCurveType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERCurveType
[types.EnterServiceType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EnterServiceType
[types.FixedPFType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FixedPFType
[types.FixedVarType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FixedVarType
[types.FreqDroopType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FreqDroopType
[types.GradientType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GradientType
[types.LimitMaxDischargeType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#LimitMaxDischargeType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
