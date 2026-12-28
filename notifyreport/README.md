# notifyreport

```go
import "github.com/evcorehq/ocpp21messages/notifyreport"
```

Package notifyreport implements the OCPP 2.1 NotifyReport message (Part 2,
Messages, section 1.56): NotifyReportRequest and NotifyReportResponse.

The request goes from the Charging Station to the CSMS. It sends the variables
that a report asked for.

NotifyReportRequest (section 1.56.1): "This contains the field definition of the
NotifyReportRequest PDU sent by the Charging Station to the CSMS."

NotifyReportResponse (section 1.56.2): "Response to a NotifyReportRequest
message. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    requestIdNumber = 1
    seqNoNumber     = 1
)

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

generatedAt, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

seqNo, err := types.NewInteger(seqNoNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifyreport.NewRequest(notifyreport.RequestFields{
    RequestId:   requestId,
    GeneratedAt: generatedAt,
    Tbc:         nil,
    SeqNo:       seqNo,
    ReportData:  nil,
    CustomData:  nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
fmt.Println("generatedAt:", request.GeneratedAt())
fmt.Println("seqNo:", request.SeqNo())
```

Output:

```text
requestId: 1
generatedAt: 2026-01-02T03:04:05Z
seqNo: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The id of the GetReportRequest or GetBaseReportRequest that requested this report" |
| `GeneratedAt` | `types.DateTime` | GeneratedAt is generatedAt, dateTime, 1..1. Spec: "Required. Timestamp of the moment this message was generated at the Charging Station." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator. Indicates whether another part of the report follows in an upcoming notifyReportRequest message. Default value when omitted is false." |
| `SeqNo` | `types.Integer` | SeqNo is seqNo, integer, 0 \<= val, 1..1. Spec: "Required. Sequence number of this message. First message starts at 0." |
| `ReportData` | `[]types.ReportDataType` | ReportData is reportData, [types.ReportDataType], 0..\*. Spec: "Optional. List of ReportData." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#Request) | Request is the OCPP 2.1 NotifyReportRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#NewRequest) | NewRequest returns the NotifyReportRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#RequestFields) | RequestFields holds the fields of a NotifyReportRequest message (section 1.56.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#Response) | Response is the OCPP 2.1 NotifyReportResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#NewResponse) | NewResponse returns the NotifyReportResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport#ResponseFields) | ResponseFields holds the fields of a NotifyReportResponse message (section 1.56.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyreport).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.ReportDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ReportDataType
