# setmonitoringlevel

```go
import "github.com/evcorehq/ocpp21messages/setmonitoringlevel"
```

Package setmonitoringlevel implements the OCPP 2.1 SetMonitoringLevel message
(Part 2, Messages, section 1.78): SetMonitoringLevelRequest and
SetMonitoringLevelResponse.

The request goes from the CSMS to the Charging Station. It sets the severity
from which the station reports events.

SetMonitoringLevelRequest (section 1.78.1): "This contains the field definition
of the SetMonitoringLevelRequest PDU sent by the CSMS to the Charging Station."

SetMonitoringLevelResponse (section 1.78.2): "This contains the field definition
of the SetMonitoringLevelResponse PDU sent by the Charging Station to the CSMS
in response to a SetMonitoringLevelRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    severityNumber = 1
)

severity, err := types.NewInteger(severityNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := setmonitoringlevel.NewRequest(
    setmonitoringlevel.RequestFields{
        Severity:   severity,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("severity:", request.Severity())
```

Output:

```text
severity: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Severity` | `types.Integer` | Severity is severity, integer, 0 \<= val, 1..1. Spec: "Required. The Charging Station SHALL only report events with a severity number lower than or equal to this severity. The severity range is 0-9, with 0 as the highest and 9 as the lowest severity level. The severity levels have the following meaning: 0-Danger Indicates lives are potentially in danger. Urgent attention is needed and action should be taken immediately. 1-Hardware Failure Indicates that the Charging Station is unable to continue regular operations due to Hardware issues. Action is required. 2-System Failure Indicates that the Charging Station is unable to continue regular operations due to software or minor hardware issues. Action is required. 3-Critical Indicates a critical error. Action is required. 4-Error Indicates a non-urgent error. Action is required. 5-Alert Indicates an alert event. Default severity for any type of monitoring event. 6-Warning Indicates a warning event. Action may be required. 7-Notice Indicates an unusual event. No immediate action is required. 8-Informational Indicates a regular operational event. May be used for reporting, measuring throughput, etc. No action is required. 9-Debug Indicates information useful to developers for debugging, not useful during operations." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Indicates whether the Charging Station was able to accept the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#Request) | Request is the OCPP 2.1 SetMonitoringLevelRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#NewRequest) | NewRequest returns the SetMonitoringLevelRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#RequestFields) | RequestFields holds the fields of a SetMonitoringLevelRequest message (section 1.78.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#Response) | Response is the OCPP 2.1 SetMonitoringLevelResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#NewResponse) | NewResponse returns the SetMonitoringLevelResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel#ResponseFields) | ResponseFields holds the fields of a SetMonitoringLevelResponse message (section 1.78.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setmonitoringlevel).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
