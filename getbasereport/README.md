# getbasereport

```go
import "github.com/evcorehq/ocpp21messages/getbasereport"
```

Package getbasereport implements the OCPP 2.1 GetBaseReport message (Part 2,
Messages, section 1.24): GetBaseReportRequest and GetBaseReportResponse.

The request goes from the CSMS to the Charging Station. It asks for a predefined
report of the device model.

GetBaseReportRequest (section 1.24.1): "This contains the field definition of
the GetBaseReportRequest PDU sent by the CSMS to the Charging Station."

GetBaseReportResponse (section 1.24.2): "This contains the field definition of
the GetBaseReportResponse PDU sent by the Charging Station to the CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#hdr-Messages)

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

reportBase := types.ReportBaseEnumTypeConfigurationInventory

request, err := getbasereport.NewRequest(getbasereport.RequestFields{
    RequestId:  requestId,
    ReportBase: reportBase,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
fmt.Println("reportBase:", request.ReportBase())
```

Output:

```text
requestId: 1
reportBase: ConfigurationInventory
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of the request." |
| `ReportBase` | `types.ReportBaseEnumType` | ReportBase is reportBase, [types.ReportBaseEnumType], 1..1. Spec: "Required. This field specifies the report base." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericDeviceModelStatusEnumType` | Status is status, [types.GenericDeviceModelStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station is able to accept this request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#Request) | Request is the OCPP 2.1 GetBaseReportRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#NewRequest) | NewRequest returns the GetBaseReportRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#RequestFields) | RequestFields holds the fields of a GetBaseReportRequest message (section 1.24.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#Response) | Response is the OCPP 2.1 GetBaseReportResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#NewResponse) | NewResponse returns the GetBaseReportResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport#ResponseFields) | ResponseFields holds the fields of a GetBaseReportResponse message (section 1.24.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getbasereport).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericDeviceModelStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericDeviceModelStatusEnumType
[types.ReportBaseEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ReportBaseEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
