# notifycustomerinformation

```go
import "github.com/evcorehq/ocpp21messages/notifycustomerinformation"
```

Package notifycustomerinformation implements the OCPP 2.1
NotifyCustomerInformation message (Part 2, Messages, section 1.46):
NotifyCustomerInformationRequest and NotifyCustomerInformationResponse.

The request goes from the Charging Station to the CSMS. It sends the data that
CustomerInformation asked for.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    seqNoNumber     = 1
    requestIdNumber = 1
)

data, err := types.NewString512("example")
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

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifycustomerinformation.NewRequest(
    notifycustomerinformation.RequestFields{
        Data:        data,
        Tbc:         nil,
        SeqNo:       seqNo,
        GeneratedAt: generatedAt,
        RequestId:   requestId,
        CustomData:  nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("data:", request.Data())
fmt.Println("seqNo:", request.SeqNo())
fmt.Println("generatedAt:", request.GeneratedAt())
fmt.Println("requestId:", request.RequestId())
```

Output:

```text
data: example
seqNo: 1
generatedAt: 2026-01-02T03:04:05Z
requestId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Data` | `types.String512` | Data is data, string\[0..512\], 1..1. Spec: "Required. (Part of) the requested data. No format specified in which the data is returned. Should be human readable." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator. Indicates whether another part of the monitoringData follows in an upcoming notifyMonitoringReportRequest message. Default value when omitted is false." |
| `SeqNo` | `types.Integer` | SeqNo is seqNo, integer, 0 \<= val, 1..1. Spec: "Required. Sequence number of this message. First message starts at 0." |
| `GeneratedAt` | `types.DateTime` | GeneratedAt is generatedAt, dateTime, 1..1. Spec: "Required. Timestamp of the moment this message was generated at the Charging Station." |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 0 \<= val, 1..1. Spec: "Required. The Id of the request." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#Request) | Request is the OCPP 2.1 NotifyCustomerInformationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#NewRequest) | NewRequest returns the NotifyCustomerInformationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#RequestFields) | RequestFields holds the fields of a NotifyCustomerInformationRequest message (section 1.46.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#Response) | Response is the OCPP 2.1 NotifyCustomerInformationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#NewResponse) | NewResponse returns the NotifyCustomerInformationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation#ResponseFields) | ResponseFields holds the fields of a NotifyCustomerInformationResponse message (section 1.46.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifycustomerinformation).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
