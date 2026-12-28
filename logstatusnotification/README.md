# logstatusnotification

```go
import "github.com/evcorehq/ocpp21messages/logstatusnotification"
```

Package logstatusnotification implements the OCPP 2.1 LogStatusNotification
message (Part 2, Messages, section 1.42): LogStatusNotificationRequest and
LogStatusNotificationResponse.

The request goes from the Charging Station to the CSMS. It reports the progress
of a log upload.

LogStatusNotificationRequest (section 1.42.1): "This contains the field
definition of the LogStatusNotificationRequest PDU sent by the Charging Station
to the CSMS."

LogStatusNotificationResponse (section 1.42.2): "This contains the field
definition of the LogStatusNotificationResponse PDU sent by the CSMS to the
Charging Station in response to LogStatusNotificationRequest. No fields are
defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := logstatusnotification.NewRequest(
    logstatusnotification.RequestFields{
        Status:     types.UploadLogStatusEnumTypeBadMessage,
        RequestId:  nil,
        StatusInfo: nil,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("status:", request.Status())
```

Output:

```text
status: BadMessage
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UploadLogStatusEnumType` | Status is status, [types.UploadLogStatusEnumType], 1..1. Spec: "Required. This contains the status of the log upload." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0..1. Spec: "Optional. The request id that was provided in GetLogRequest that started this log upload. This field is mandatory, unless the message was triggered by a TriggerMessageRequest AND there is no log upload ongoing." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. (2.1) Detailed status info" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#Request) | Request is the OCPP 2.1 LogStatusNotificationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#NewRequest) | NewRequest returns the LogStatusNotificationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#RequestFields) | RequestFields holds the fields of a LogStatusNotificationRequest message (section 1.42.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#Response) | Response is the OCPP 2.1 LogStatusNotificationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#NewResponse) | NewResponse returns the LogStatusNotificationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification#ResponseFields) | ResponseFields holds the fields of a LogStatusNotificationResponse message (section 1.42.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/logstatusnotification).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.UploadLogStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#UploadLogStatusEnumType
