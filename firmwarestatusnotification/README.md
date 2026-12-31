# firmwarestatusnotification

```go
import "github.com/evcorehq/ocpp21messages/firmwarestatusnotification"
```

Package firmwarestatusnotification implements the OCPP 2.1
FirmwareStatusNotification message (Part 2, Messages, section 1.22):
FirmwareStatusNotificationRequest and FirmwareStatusNotificationResponse.

The request goes from the Charging Station to the CSMS. It reports the progress
of a firmware update.

FirmwareStatusNotificationRequest (section 1.22.1): "This contains the field
definition of the FirmwareStatusNotificationRequest PDU sent by the Charging
Station to the CSMS."

FirmwareStatusNotificationResponse (section 1.22.2): "This contains the field
definition of the FirmwareStatusNotificationResponse PDU sent by the CSMS to the
Charging Station in response to a FirmwareStatusNotificationRequest. No fields
are defined."

The spec says two different things about requestId. L01.FR.20 makes it mandatory
for every status except Idle. The field also may be absent when "the message was
triggered by a TriggerMessageRequest AND there is no firmware update ongoing",
and such a message can have another status, the last one that was sent
(L01.FR.26). A message value does not hold why the Charging Station sent it, so
this package accepts a missing requestId with every status.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := firmwarestatusnotification.NewRequest(
    firmwarestatusnotification.RequestFields{
        Status:     types.FirmwareStatusEnumTypeDownloaded,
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
status: Downloaded
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.FirmwareStatusEnumType` | Status is status, [types.FirmwareStatusEnumType], 1..1. Spec: "Required. This contains the progress status of the firmware installation." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0..1. Spec: "Optional. The request id that was provided in the UpdateFirmwareRequest that started this firmware update. This field is mandatory, unless the message was triggered by a TriggerMessageRequest AND there is no firmware update ongoing." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. (2.1) Detailed status info" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#Request) | Request is the OCPP 2.1 FirmwareStatusNotificationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#NewRequest) | NewRequest returns the FirmwareStatusNotificationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#RequestFields) | RequestFields holds the fields of a FirmwareStatusNotificationRequest message (section 1.22.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#Response) | Response is the OCPP 2.1 FirmwareStatusNotificationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#NewResponse) | NewResponse returns the FirmwareStatusNotificationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification#ResponseFields) | ResponseFields holds the fields of a FirmwareStatusNotificationResponse message (section 1.22.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/firmwarestatusnotification).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.FirmwareStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#FirmwareStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
