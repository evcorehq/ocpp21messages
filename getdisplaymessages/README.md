# getdisplaymessages

```go
import "github.com/evcorehq/ocpp21messages/getdisplaymessages"
```

Package getdisplaymessages implements the OCPP 2.1 GetDisplayMessages message
(Part 2, Messages, section 1.30): GetDisplayMessagesRequest and
GetDisplayMessagesResponse.

The request goes from the CSMS to the Charging Station. It asks for the messages
that the station can display.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#hdr-Messages)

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

request, err := getdisplaymessages.NewRequest(
    getdisplaymessages.RequestFields{
        Id:         nil,
        RequestId:  requestId,
        Priority:   nil,
        State:      nil,
        CustomData: nil,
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
| `Id` | `[]types.Integer` | Id is id, integer, 0 \<= val, 0..\*. Spec: "Optional. If provided the Charging Station shall return Display Messages of the given ids. This field SHALL NOT contain more ids than set in NumberOfDisplayMessages.maxLimit" |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. The Id of this request." |
| `Priority` | `*types.MessagePriorityEnumType` | Priority is priority, [types.MessagePriorityEnumType], 0..1. Spec: "Optional. If provided the Charging Station shall return Display Messages with the given priority only." |
| `State` | `*types.MessageStateEnumType` | State is state, [types.MessageStateEnumType], 0..1. Spec: "Optional. If provided the Charging Station shall return Display Messages with the given state only." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GetDisplayMessagesStatusEnumType` | Status is status, [types.GetDisplayMessagesStatusEnumType], 1..1. Spec: "Required. Indicates if the Charging Station has Display Messages that match the request criteria in the GetDisplayMessagesRequest" |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#Request) | Request is the OCPP 2.1 GetDisplayMessagesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#NewRequest) | NewRequest returns the GetDisplayMessagesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#RequestFields) | RequestFields holds the fields of a GetDisplayMessagesRequest message (section 1.30.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#Response) | Response is the OCPP 2.1 GetDisplayMessagesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#NewResponse) | NewResponse returns the GetDisplayMessagesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages#ResponseFields) | ResponseFields holds the fields of a GetDisplayMessagesResponse message (section 1.30.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getdisplaymessages).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GetDisplayMessagesStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetDisplayMessagesStatusEnumType
[types.MessagePriorityEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MessagePriorityEnumType
[types.MessageStateEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#MessageStateEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
