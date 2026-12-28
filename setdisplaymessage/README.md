# setdisplaymessage

```go
import "github.com/evcorehq/ocpp21messages/setdisplaymessage"
```

Package setdisplaymessage implements the OCPP 2.1 SetDisplayMessage message
(Part 2, Messages, section 1.76): SetDisplayMessageRequest and
SetDisplayMessageResponse.

The request goes from the CSMS to the Charging Station. It sets a message for
the display.

SetDisplayMessageRequest (section 1.76.1): "This contains the field definition
of the SetDisplayMessageRequest PDU sent by the CSMS to the Charging Station.
The CSMS asks the Charging Station to configure a new display message that the
Charging Station will display (in the future). See also O01 - Set Display
Message, O02 - Set Display Message for Transaction and O06 - Replace Display
Message"

SetDisplayMessageResponse (section 1.76.2): "This contains the field definition
of the SetDisplayMessageResponse PDU sent by the Charging Station to the CSMS in
a response to a SetDisplayMessageRequest. See also O01 - Set Display Message,
O02 - Set Display Message for Transaction and O06 - Replace Display Message"

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

content, err := types.NewString1024("example")
if err != nil {
    fmt.Println(err)

    return
}

messageContent, err := types.NewMessageContentType(
    types.MessageContentTypeFields{
        Format:     types.MessageFormatEnumTypeASCII,
        Language:   nil,
        Content:    content,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

messageInfo, err := types.NewMessageInfoType(types.MessageInfoTypeFields{
    Id:            idValue,
    Priority:      types.MessagePriorityEnumTypeAlwaysFront,
    State:         nil,
    StartDateTime: nil,
    EndDateTime:   nil,
    TransactionId: nil,
    Message:       messageContent,
    Display:       nil,
    MessageExtra:  nil,
    CustomData:    nil,
})
if err != nil {
    fmt.Println(err)

    return
}

request, err := setdisplaymessage.NewRequest(
    setdisplaymessage.RequestFields{
        Message:    messageInfo,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("message:", request.Message())
```

Output:

```text
message: MessageInfoType{id: 1, priority: AlwaysFront, message: MessageContentType{format: ASCII, content: example}}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Message` | `types.MessageInfoType` | Message is message, [types.MessageInfoType], 1..1. Spec: "Required. Message to be configured in the Charging Station, to be displayed." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DisplayMessageStatusEnumType` | Status is status, [types.DisplayMessageStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station is able to display the message." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#Request) | Request is the OCPP 2.1 SetDisplayMessageRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#NewRequest) | NewRequest returns the SetDisplayMessageRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#RequestFields) | RequestFields holds the fields of a SetDisplayMessageRequest message (section 1.76.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#Response) | Response is the OCPP 2.1 SetDisplayMessageResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#NewResponse) | NewResponse returns the SetDisplayMessageResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage#ResponseFields) | ResponseFields holds the fields of a SetDisplayMessageResponse message (section 1.76.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setdisplaymessage).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DisplayMessageStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DisplayMessageStatusEnumType
[types.MessageInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MessageInfoType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
