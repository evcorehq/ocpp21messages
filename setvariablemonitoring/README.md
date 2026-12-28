# setvariablemonitoring

```go
import "github.com/evcorehq/ocpp21messages/setvariablemonitoring"
```

Package setvariablemonitoring implements the OCPP 2.1 SetVariableMonitoring
message (Part 2, Messages, section 1.80): SetVariableMonitoringRequest and
SetVariableMonitoringResponse.

The request goes from the CSMS to the Charging Station. It sets monitors on
variables.

SetVariableMonitoringRequest (section 1.80.1): "This contains the field
definition of the SetVariableMonitoringRequest PDU sent by the CSMS to the
Charging Station."

SetVariableMonitoringResponse (section 1.80.2): "This contains the field
definition of the SetVariableMonitoringResponse PDU sent by the Charging Station
to the CSMS in response to a SetVariableMonitoringRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    severityNumber = 1
)

value, err := types.NewDecimal("1")
if err != nil {
    fmt.Println(err)

    return
}

severity, err := types.NewInteger(severityNumber)
if err != nil {
    fmt.Println(err)

    return
}

name, err := types.NewIdentifierString50("example")
if err != nil {
    fmt.Println(err)

    return
}

component, err := types.NewComponentType(types.ComponentTypeFields{
    Name:       name,
    Instance:   nil,
    Evse:       nil,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

name2, err := types.NewIdentifierString50("example")
if err != nil {
    fmt.Println(err)

    return
}

variable := types.NewVariableType(types.VariableTypeFields{
    Name:       name2,
    Instance:   nil,
    CustomData: nil,
})

setMonitoringData, err := types.NewSetMonitoringDataType(
    types.SetMonitoringDataTypeFields{
        Id:                  nil,
        Transaction:         nil,
        Value:               value,
        Type:                types.MonitorEnumTypeUpperThreshold,
        Severity:            severity,
        Component:           component,
        Variable:            variable,
        PeriodicEventStream: nil,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := setvariablemonitoring.NewRequest(
    setvariablemonitoring.RequestFields{
        SetMonitoringData: []types.SetMonitoringDataType{setMonitoringData},
        CustomData:        nil,
    },
)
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
| `SetMonitoringData` | `[]types.SetMonitoringDataType` | SetMonitoringData is setMonitoringData, [types.SetMonitoringDataType], 1..\*. Spec: "Required. List of MonitoringData containing monitoring settings." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `SetMonitoringResult` | `[]types.SetMonitoringResultType` | SetMonitoringResult is setMonitoringResult, [types.SetMonitoringResultType], 1..\*. Spec: "Required. List of result statuses per monitor." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#Request) | Request is the OCPP 2.1 SetVariableMonitoringRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#NewRequest) | NewRequest returns the SetVariableMonitoringRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#RequestFields) | RequestFields holds the fields of a SetVariableMonitoringRequest message (section 1.80.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#Response) | Response is the OCPP 2.1 SetVariableMonitoringResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#NewResponse) | NewResponse returns the SetVariableMonitoringResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring#ResponseFields) | ResponseFields holds the fields of a SetVariableMonitoringResponse message (section 1.80.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setvariablemonitoring).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.SetMonitoringDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#SetMonitoringDataType
[types.SetMonitoringResultType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#SetMonitoringResultType
