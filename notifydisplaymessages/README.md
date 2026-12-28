# notifydisplaymessages

```go
import "github.com/evcorehq/ocpp21messages/notifydisplaymessages"
```

Package notifydisplaymessages implements the OCPP 2.1 NotifyDisplayMessages
message (Part 2, Messages, section 1.49): NotifyDisplayMessagesRequest and
NotifyDisplayMessagesResponse.

The request goes from the Charging Station to the CSMS. It sends the messages
that GetDisplayMessages asked for.

NotifyDisplayMessagesRequest (section 1.49.1): "This contains the field
definition of the NotifyDisplayMessagesRequest PDU sent by the Charging Station
to the CSMS."

NotifyDisplayMessagesResponse (section 1.49.2): "The
NotifyDisplayMessagesResponse message is sent by the CSMS to the Charging
Station in response to a NotifyDisplayMessagesRequest. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#hdr-Messages)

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

request, err := notifydisplaymessages.NewRequest(
    notifydisplaymessages.RequestFields{
        RequestId:   requestId,
        Tbc:         nil,
        MessageInfo: nil,
        CustomData:  nil,
    },
)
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
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The id of the GetDisplayMessagesRequest that requested this message." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator. Indicates whether another part of the report follows in an upcoming NotifyDisplayMessagesRequest message. Default value when omitted is false." |
| `MessageInfo` | `[]types.MessageInfoType` | MessageInfo is messageInfo, [types.MessageInfoType], 0..\*. Spec: "Optional. The requested display message as configured in the Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#Request) | Request is the OCPP 2.1 NotifyDisplayMessagesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#NewRequest) | NewRequest returns the NotifyDisplayMessagesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#RequestFields) | RequestFields holds the fields of a NotifyDisplayMessagesRequest message (section 1.49.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#Response) | Response is the OCPP 2.1 NotifyDisplayMessagesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#NewResponse) | NewResponse returns the NotifyDisplayMessagesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages#ResponseFields) | ResponseFields holds the fields of a NotifyDisplayMessagesResponse message (section 1.49.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifydisplaymessages).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.MessageInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MessageInfoType
