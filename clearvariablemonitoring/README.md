# clearvariablemonitoring

```go
import "github.com/evcorehq/ocpp21messages/clearvariablemonitoring"
```

Package clearvariablemonitoring implements the OCPP 2.1 ClearVariableMonitoring
message (Part 2, Messages, section 1.16): ClearVariableMonitoringRequest and
ClearVariableMonitoringResponse.

The request goes from the CSMS to the Charging Station. It removes monitors from
variables.

ClearVariableMonitoringRequest (section 1.16.1): "This contains the field
definition of the ClearVariableMonitoringRequest PDU sent by the CSMS to the
Charging Station."

ClearVariableMonitoringResponse (section 1.16.2): "This contains the field
definition of the ClearVariableMonitoringResponse PDU sent by the Charging
Station to the CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := clearvariablemonitoring.NewRequest(
    clearvariablemonitoring.RequestFields{
        Id:         []types.Integer{idValue},
        CustomData: nil,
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
| `Id` | `[]types.Integer` | Id is id, integer, 0 \<= val, 1..\*. Spec: "Required. List of the monitors to be cleared, identified by there Id." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ClearMonitoringResult` | `[]types.ClearMonitoringResultType` | ClearMonitoringResult is clearMonitoringResult, [types.ClearMonitoringResultType], 1..\*. Spec: "Required. List of status per monitor." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#Request) | Request is the OCPP 2.1 ClearVariableMonitoringRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#NewRequest) | NewRequest returns the ClearVariableMonitoringRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#RequestFields) | RequestFields holds the fields of a ClearVariableMonitoringRequest message (section 1.16.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#Response) | Response is the OCPP 2.1 ClearVariableMonitoringResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#NewResponse) | NewResponse returns the ClearVariableMonitoringResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring#ResponseFields) | ResponseFields holds the fields of a ClearVariableMonitoringResponse message (section 1.16.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearvariablemonitoring).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ClearMonitoringResultType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ClearMonitoringResultType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
