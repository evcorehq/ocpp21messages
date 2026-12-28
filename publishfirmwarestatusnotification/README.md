# publishfirmwarestatusnotification

```go
import "github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification"
```

Package publishfirmwarestatusnotification implements the OCPP 2.1
PublishFirmwareStatusNotification message (Part 2, Messages, section 1.61):
PublishFirmwareStatusNotificationRequest and
PublishFirmwareStatusNotificationResponse.

The request goes from the Charging Station to the CSMS. It reports the progress
of PublishFirmware.

PublishFirmwareStatusNotificationRequest (section 1.61.1): "This contains the
field definition of the PublishFirmwareStatusNotificationRequest PDU sent by the
Charging Station to the CSMS."

PublishFirmwareStatusNotificationResponse (section 1.61.2): "This contains the
field definition of the PublishFirmwareStatusNotificationResponse PDU sent by
the CSMS to the Charging station in response to a
PublishFirmwareStatusNotificationRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := publishfirmwarestatusnotification.NewRequest(
    publishfirmwarestatusnotification.RequestFields{
        Status:     types.PublishFirmwareStatusEnumTypeIdle,
        Location:   nil,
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
status: Idle
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.PublishFirmwareStatusEnumType` | Status is status, [types.PublishFirmwareStatusEnumType], 1..1. Spec: "Required. This contains the progress status of the publishfirmware installation." |
| `Location` | `[]types.String2000` | Location is location, string\[0..2000\], 0..\*. Spec: "Optional. Required if status is Published. Can be multiple URI’s, if the Local Controller supports e.g. HTTP, HTTPS, and FTP." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0 \<= val, 0..1. Spec: "Optional. The request id that was provided in the PublishFirmwareRequest which triggered this action." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. (2.1) Detailed status info" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#Request) | Request is the OCPP 2.1 PublishFirmwareStatusNotificationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#NewRequest) | NewRequest returns the PublishFirmwareStatusNotificationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#RequestFields) | RequestFields holds the fields of a PublishFirmwareStatusNotificationRequest message (section 1.61.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#Response) | Response is the OCPP 2.1 PublishFirmwareStatusNotificationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#NewResponse) | NewResponse returns the PublishFirmwareStatusNotificationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification#ResponseFields) | ResponseFields holds the fields of a PublishFirmwareStatusNotificationResponse message (section 1.61.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/publishfirmwarestatusnotification).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.PublishFirmwareStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#PublishFirmwareStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
