# notifymonitoringreport

```go
import "github.com/evcorehq/ocpp21messages/notifymonitoringreport"
```

Package notifymonitoringreport implements the OCPP 2.1 NotifyMonitoringReport
message (Part 2, Messages, section 1.53): NotifyMonitoringReportRequest and
NotifyMonitoringReportResponse.

The request goes from the Charging Station to the CSMS. It sends the monitors
that GetMonitoringReport asked for.

NotifyMonitoringReportRequest (section 1.53.1): "This contains the field
definition of the NotifyMonitoringRequest PDU sent by the Charging Station to
the CSMS."

NotifyMonitoringReportResponse (section 1.53.2): "Response to a
NotifyMonitoringRequest message. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#hdr-Messages)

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

seqNo, err := types.NewInteger(seqNoNumber)
if err != nil {
    fmt.Println(err)

    return
}

generatedAt, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifymonitoringreport.NewRequest(
    notifymonitoringreport.RequestFields{
        RequestId:   requestId,
        Tbc:         nil,
        SeqNo:       seqNo,
        GeneratedAt: generatedAt,
        Monitor:     nil,
        CustomData:  nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
fmt.Println("seqNo:", request.SeqNo())
fmt.Println("generatedAt:", request.GeneratedAt())
```

Output:

```text
requestId: 1
seqNo: 1
generatedAt: 2026-01-02T03:04:05Z
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The id of the GetMonitoringRequest that requested this report." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator. Indicates whether another part of the monitoringData follows in an upcoming notifyMonitoringReportRequest message. Default value when omitted is false." |
| `SeqNo` | `types.Integer` | SeqNo is seqNo, integer, 0 \<= val, 1..1. Spec: "Required. Sequence number of this message. First message starts at 0." |
| `GeneratedAt` | `types.DateTime` | GeneratedAt is generatedAt, dateTime, 1..1. Spec: "Required. Timestamp of the moment this message was generated at the Charging Station." |
| `Monitor` | `[]types.MonitoringDataType` | Monitor is monitor, [types.MonitoringDataType], 0..\*. Spec: "Optional. List of MonitoringData containing monitoring settings." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#Request) | Request is the OCPP 2.1 NotifyMonitoringReportRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#NewRequest) | NewRequest returns the NotifyMonitoringReportRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#RequestFields) | RequestFields holds the fields of a NotifyMonitoringReportRequest message (section 1.53.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#Response) | Response is the OCPP 2.1 NotifyMonitoringReportResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#NewResponse) | NewResponse returns the NotifyMonitoringReportResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport#ResponseFields) | ResponseFields holds the fields of a NotifyMonitoringReportResponse message (section 1.53.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifymonitoringreport).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.MonitoringDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MonitoringDataType
