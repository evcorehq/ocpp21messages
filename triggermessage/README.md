# triggermessage

```go
import "github.com/evcorehq/ocpp21messages/triggermessage"
```

Package triggermessage implements the OCPP 2.1 TriggerMessage message (Part 2,
Messages, section 1.85): TriggerMessageRequest and TriggerMessageResponse.

The request goes from the CSMS to the Charging Station. It asks the station to
send a message now.

TriggerMessageRequest (section 1.85.1): "This contains the field definition of
the TriggerMessageRequest PDU sent by the CSMS to the Charging Station."

TriggerMessageResponse (section 1.85.2): "This contains the field definition of
the TriggerMessageResponse PDU sent by the Charging Station to the CSMS in
response to TriggerMessageResponse."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
requestedMessage := types.MessageTriggerEnumTypeBootNotification

request, err := triggermessage.NewRequest(triggermessage.RequestFields{
    RequestedMessage: requestedMessage,
    CustomTrigger:    nil,
    Evse:             nil,
    CustomData:       nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestedMessage:", request.RequestedMessage())
```

Output:

```text
requestedMessage: BootNotification
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestedMessage` | `types.MessageTriggerEnumType` | RequestedMessage is requestedMessage, [types.MessageTriggerEnumType], 1..1. Spec: "Required. Type of message to be triggered." |
| `CustomTrigger` | `*types.String50` | CustomTrigger is customTrigger, string\[0..50\], 0..1. Spec: "Optional. (2.1) When requestedMessage = CustomTrigger this will trigger sending the corresponding message in field customTrigger, if supported by Charging Station." |
| `Evse` | `*types.EVSEType` | Evse is evse, [types.EVSEType], 0..1. Spec: "Optional. Can be used to specifiy the EVSE and Connector if required for the message which needs to be sent." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.TriggerMessageStatusEnumType` | Status is status, [types.TriggerMessageStatusEnumType], 1..1. Spec: "Required. Indicates whether the Charging Station will send the requested notification or not." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#Request) | Request is the OCPP 2.1 TriggerMessageRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#NewRequest) | NewRequest returns the TriggerMessageRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#RequestFields) | RequestFields holds the fields of a TriggerMessageRequest message (section 1.85.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#Response) | Response is the OCPP 2.1 TriggerMessageResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#NewResponse) | NewResponse returns the TriggerMessageResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage#ResponseFields) | ResponseFields holds the fields of a TriggerMessageResponse message (section 1.85.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/triggermessage).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.EVSEType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EVSEType
[types.MessageTriggerEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MessageTriggerEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.TriggerMessageStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TriggerMessageStatusEnumType
