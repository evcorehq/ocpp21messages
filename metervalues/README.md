# metervalues

```go
import "github.com/evcorehq/ocpp21messages/metervalues"
```

Package metervalues implements the OCPP 2.1 MeterValues message (Part 2,
Messages, section 1.43): MeterValuesRequest and MeterValuesResponse.

The request goes from the Charging Station to the CSMS. It sends meter samples
outside a transaction.

MeterValuesRequest (section 1.43.1): "This contains the field definition of the
MeterValuesRequest PDU sent by the Charging Station to the CSMS. This message
might be removed in a future version of OCPP. It will be replaced by Device
Management Monitoring events."

MeterValuesResponse (section 1.43.2): "This contains the field definition of the
MeterValuesResponse PDU sent by the CSMS to the Charging Station in response to
a MeterValuesRequest PDU. This message might be removed in a future version of
OCPP. It will be replaced by Device Management Monitoring events. No fields are
defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#hdr-Messages)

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

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

value, err := types.NewDecimal("1")
if err != nil {
    fmt.Println(err)

    return
}

sampledValue, err := types.NewSampledValueType(types.SampledValueTypeFields{
    Value:            value,
    Measurand:        nil,
    Context:          nil,
    Phase:            nil,
    Location:         nil,
    SignedMeterValue: nil,
    UnitOfMeasure:    nil,
    CustomData:       nil,
})
if err != nil {
    fmt.Println(err)

    return
}

meterValue, err := types.NewMeterValueType(types.MeterValueTypeFields{
    Timestamp:    timestamp,
    SampledValue: []types.SampledValueType{sampledValue},
    CustomData:   nil,
})
if err != nil {
    fmt.Println(err)

    return
}

request, err := metervalues.NewRequest(metervalues.RequestFields{
    EvseId:     evseId,
    MeterValue: []types.MeterValueType{meterValue},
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
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. This contains a number (>0) designating an EVSE of the Charging Station. ‘0’ (zero) is used to designate the main power meter." |
| `MeterValue` | `[]types.MeterValueType` | MeterValue is meterValue, [types.MeterValueType], 1..\*. Spec: "Required. The sampled meter values with timestamps. The following Configuration Variables are used to configure which measurands are sent: - AlignedDataMeasurands - AlignedDataUpstreamMeasurands" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#Request) | Request is the OCPP 2.1 MeterValuesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#NewRequest) | NewRequest returns the MeterValuesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#RequestFields) | RequestFields holds the fields of a MeterValuesRequest message (section 1.43.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#Response) | Response is the OCPP 2.1 MeterValuesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#NewResponse) | NewResponse returns the MeterValuesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues#ResponseFields) | ResponseFields holds the fields of a MeterValuesResponse message (section 1.43.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/metervalues).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.MeterValueType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MeterValueType
