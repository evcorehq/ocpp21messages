# cleardisplaymessage

```go
import "github.com/evcorehq/ocpp21messages/cleardisplaymessage"
```

Package cleardisplaymessage implements the OCPP 2.1 ClearDisplayMessage message
(Part 2, Messages, section 1.13): ClearDisplayMessageRequest and
ClearDisplayMessageResponse.

The request goes from the CSMS to the Charging Station. It removes a message
from the display.

ClearDisplayMessageRequest (section 1.13.1): "This contains the field definition
of the ClearDisplayMessageRequest PDU sent by the CSMS to the Charging Station.
The CSMS asks the Charging Station to clear a display message that has been
configured in the Charging Station to be cleared/removed. See also O05 - Clear a
Display Message."

ClearDisplayMessageResponse (section 1.13.2): "This contains the field
definition of the ClearDisplayMessageResponse PDU sent by the Charging Station
to the CSMS in a response to a ClearDisplayMessageRequest. See also O05 - Clear
a Display Message."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#hdr-Messages)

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

request, err := cleardisplaymessage.NewRequest(
    cleardisplaymessage.RequestFields{
        Id:         idValue,
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("id:", request.Id())
```

Output:

```text
id: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Id` | `types.Integer` | Id is id, integer, 0 \<= val, 1..1. Spec: "Required. Id of the message that SHALL be removed from the Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ClearMessageStatusEnumType` | Status is status, [types.ClearMessageStatusEnumType], 1..1. Spec: "Required. Returns whether the Charging Station has been able to remove the message." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#Request) | Request is the OCPP 2.1 ClearDisplayMessageRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#NewRequest) | NewRequest returns the ClearDisplayMessageRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#RequestFields) | RequestFields holds the fields of a ClearDisplayMessageRequest message (section 1.13.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#Response) | Response is the OCPP 2.1 ClearDisplayMessageResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#NewResponse) | NewResponse returns the ClearDisplayMessageResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage#ResponseFields) | ResponseFields holds the fields of a ClearDisplayMessageResponse message (section 1.13.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/cleardisplaymessage).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ClearMessageStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ClearMessageStatusEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
