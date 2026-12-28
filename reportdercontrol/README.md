# reportdercontrol

```go
import "github.com/evcorehq/ocpp21messages/reportdercontrol"
```

Package reportdercontrol implements the OCPP 2.1 ReportDERControl message (Part
2, Messages, section 1.64): ReportDERControlRequest and
ReportDERControlResponse.

The request goes from the Charging Station to the CSMS. It sends the DER
controls that GetDERControl asked for.

ReportDERControlRequest (section 1.64.1): "Reports DER controls requested by a
GetDERControlRequest message. The report may consist of more than one message."

ReportDERControlResponse (section 1.64.2): "This is an empty message sent by
CSMS in response to a ReportDERControlRequest message."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#hdr-Messages)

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

request, err := reportdercontrol.NewRequest(reportdercontrol.RequestFields{
    RequestId:         requestId,
    Tbc:               nil,
    FixedPFAbsorb:     nil,
    FixedPFInject:     nil,
    FixedVar:          nil,
    LimitMaxDischarge: nil,
    FreqDroop:         nil,
    EnterService:      nil,
    Gradient:          nil,
    Curve:             nil,
    CustomData:        nil,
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
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. RequestId from GetDERControlRequest." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. To Be Continued. Default value when omitted: false. False indicates that there are no further messages as part of this report." |
| `FixedPFAbsorb` | `[]types.FixedPFGetType` | FixedPFAbsorb is fixedPFAbsorb, [types.FixedPFGetType], 0..24. Spec: "Optional. Fixed power factor setpoint when absorbing active power" |
| `FixedPFInject` | `[]types.FixedPFGetType` | FixedPFInject is fixedPFInject, [types.FixedPFGetType], 0..24. Spec: "Optional. Fixed power factor setpoint when injecting active power" |
| `FixedVar` | `[]types.FixedVarGetType` | FixedVar is fixedVar, [types.FixedVarGetType], 0..24. Spec: "Optional. Fixed reactive power setting" |
| `LimitMaxDischarge` | `[]types.LimitMaxDischargeGetType` | LimitMaxDischarge is limitMaxDischarge, [types.LimitMaxDischargeGetType], 0..24. Spec: "Optional. Limit maximum discharge as percentage of rated capability" |
| `FreqDroop` | `[]types.FreqDroopGetType` | FreqDroop is freqDroop, [types.FreqDroopGetType], 0..24. Spec: "Optional. Frequency-Watt parameterized mode" |
| `EnterService` | `[]types.EnterServiceGetType` | EnterService is enterService, [types.EnterServiceGetType], 0..24. Spec: "Optional. Enter service after trip parameters" |
| `Gradient` | `[]types.GradientGetType` | Gradient is gradient, [types.GradientGetType], 0..24. Spec: "Optional. Gradient settings" |
| `Curve` | `[]types.DERCurveGetType` | Curve is curve, [types.DERCurveGetType], 0..24. Spec: "Optional. Voltage/Frequency/Active/Reactive curve" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#Request) | Request is the OCPP 2.1 ReportDERControlRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#NewRequest) | NewRequest returns the ReportDERControlRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#RequestFields) | RequestFields holds the fields of a ReportDERControlRequest message (section 1.64.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#Response) | Response is the OCPP 2.1 ReportDERControlResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#NewResponse) | NewResponse returns the ReportDERControlResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol#ResponseFields) | ResponseFields holds the fields of a ReportDERControlResponse message (section 1.64.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportdercontrol).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DERCurveGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERCurveGetType
[types.EnterServiceGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EnterServiceGetType
[types.FixedPFGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FixedPFGetType
[types.FixedVarGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FixedVarGetType
[types.FreqDroopGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FreqDroopGetType
[types.GradientGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GradientGetType
[types.LimitMaxDischargeGetType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#LimitMaxDischargeGetType
