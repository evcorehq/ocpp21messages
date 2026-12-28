# getreport

```go
import "github.com/evcorehq/ocpp21messages/getreport"
```

Package getreport implements the OCPP 2.1 GetReport message (Part 2, Messages,
section 1.36): GetReportRequest and GetReportResponse.

The request goes from the CSMS to the Charging Station. It asks for the
variables of selected components.

GetReportRequest (section 1.36.1): "This contains the field definition of the
GetReportRequest PDU sent by the CSMS to the Charging Station."

GetReportResponse (section 1.36.2): "The response to a GetReportRequest, sent by
the Charging Station to the CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#hdr-Messages)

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

request, err := getreport.NewRequest(getreport.RequestFields{
    RequestId:         requestId,
    ComponentCriteria: nil,
    ComponentVariable: nil,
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
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of the request." |
| `ComponentCriteria` | `[]types.ComponentCriterionEnumType` | ComponentCriteria is componentCriteria, [types.ComponentCriterionEnumType], 0..4. Spec: "Optional. This field contains criteria for components for which a report is requested" |
| `ComponentVariable` | `[]types.ComponentVariableType` | ComponentVariable is componentVariable, [types.ComponentVariableType], 0..\*. Spec: "Optional. This field specifies the components and variables for which a report is requested." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericDeviceModelStatusEnumType` | Status is status, [types.GenericDeviceModelStatusEnumType], 1..1. Spec: "Required. This field indicates whether the Charging Station was able to accept the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#Request) | Request is the OCPP 2.1 GetReportRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#NewRequest) | NewRequest returns the GetReportRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#RequestFields) | RequestFields holds the fields of a GetReportRequest message (section 1.36.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#Response) | Response is the OCPP 2.1 GetReportResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#NewResponse) | NewResponse returns the GetReportResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport#ResponseFields) | ResponseFields holds the fields of a GetReportResponse message (section 1.36.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getreport).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ComponentCriterionEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ComponentCriterionEnumType
[types.ComponentVariableType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ComponentVariableType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericDeviceModelStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericDeviceModelStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
