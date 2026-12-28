# openperiodiceventstream

```go
import "github.com/evcorehq/ocpp21messages/openperiodiceventstream"
```

Package openperiodiceventstream implements the OCPP 2.1 OpenPeriodicEventStream
message (Part 2, Messages, section 1.59): OpenPeriodicEventStreamRequest and
OpenPeriodicEventStreamResponse.

The request goes from the Charging Station to the CSMS. It opens a periodic
event stream for a monitored variable.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber                   = 1
    variableMonitoringIdNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

variableMonitoringId, err := types.NewInteger(variableMonitoringIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

periodicEventStreamParams, err := types.NewPeriodicEventStreamParamsType(
    types.PeriodicEventStreamParamsTypeFields{
        Interval:   nil,
        Values:     nil,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

constantStreamData, err := types.NewConstantStreamDataType(
    types.ConstantStreamDataTypeFields{
        Id:                   idValue,
        VariableMonitoringId: variableMonitoringId,
        Params:               periodicEventStreamParams,
        CustomData:           nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request := openperiodiceventstream.NewRequest(
    openperiodiceventstream.RequestFields{
        ConstantStreamData: constantStreamData,
        CustomData:         nil,
    },
)

fmt.Println("constantStreamData:", request.ConstantStreamData())
```

Output:

```text
constantStreamData: ConstantStreamDataType{id: 1, variableMonitoringId: 1, params: PeriodicEventStreamParamsType{}}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ConstantStreamData` | `types.ConstantStreamDataType` | ConstantStreamData is constantStreamData, [types.ConstantStreamDataType], 1..1. Spec: "Required. Constant part of stream data" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Result of request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status info" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#Request) | Request is the OCPP 2.1 OpenPeriodicEventStreamRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#NewRequest) | NewRequest returns the OpenPeriodicEventStreamRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#RequestFields) | RequestFields holds the fields of an OpenPeriodicEventStreamRequest message (section 1.59.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#Response) | Response is the OCPP 2.1 OpenPeriodicEventStreamResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#NewResponse) | NewResponse returns the OpenPeriodicEventStreamResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream#ResponseFields) | ResponseFields holds the fields of an OpenPeriodicEventStreamResponse message (section 1.59.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/openperiodiceventstream).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ConstantStreamDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ConstantStreamDataType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
