# notifyperiodiceventstream

```go
import "github.com/evcorehq/ocpp21messages/notifyperiodiceventstream"
```

Package notifyperiodiceventstream implements the OCPP 2.1
NotifyPeriodicEventStream message (Part 2, Messages, section 1.54). It is a
message of messageType SEND: it has no response, so the package has a Request
and no Response.

The message goes from the Charging Station to the CSMS. It sends the values of a
periodic event stream, and gets no response.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyperiodiceventstream#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber      = 1
    pendingNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

pending, err := types.NewInteger(pendingNumber)
if err != nil {
    fmt.Println(err)

    return
}

basetime, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

tValue, err := types.NewDecimal("1")
if err != nil {
    fmt.Println(err)

    return
}

vValue, err := types.NewString2500("example")
if err != nil {
    fmt.Println(err)

    return
}

streamDataElement := types.NewStreamDataElementType(
    types.StreamDataElementTypeFields{
        T:          tValue,
        V:          vValue,
        CustomData: nil,
    },
)

request, err := notifyperiodiceventstream.NewRequest(
    notifyperiodiceventstream.RequestFields{
        Id:         idValue,
        Pending:    pending,
        Basetime:   basetime,
        Data:       []types.StreamDataElementType{streamDataElement},
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("id:", request.Id())
fmt.Println("pending:", request.Pending())
fmt.Println("basetime:", request.Basetime())
```

Output:

```text
id: 1
pending: 1
basetime: 2026-01-02T03:04:05Z
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Id` | `types.Integer` | Id is id, integer, 0 \<= val, 1..1. Spec: "Required. Id of stream." |
| `Pending` | `types.Integer` | Pending is pending, integer, 0 \<= val, 1..1. Spec: "Required. Number of data elements still pending to be sent." |
| `Basetime` | `types.DateTime` | Basetime is basetime, dateTime, 1..1. Spec: "Required. Base timestamp to add to time offset of values." |
| `Data` | `[]types.StreamDataElementType` | Data is data, [types.StreamDataElementType], 1..\*. Spec: "Required. Variable part of stream data" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyperiodiceventstream#Request) | Request is the OCPP 2.1 NotifyPeriodicEventStream message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyperiodiceventstream#NewRequest) | NewRequest returns the NotifyPeriodicEventStream message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyperiodiceventstream#RequestFields) | RequestFields holds the fields of a NotifyPeriodicEventStream message (section 1.54). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyperiodiceventstream).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StreamDataElementType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StreamDataElementType
