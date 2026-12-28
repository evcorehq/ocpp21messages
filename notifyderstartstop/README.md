# notifyderstartstop

```go
import "github.com/evcorehq/ocpp21messages/notifyderstartstop"
```

Package notifyderstartstop implements the OCPP 2.1 NotifyDERStartStop message
(Part 2, Messages, section 1.48): NotifyDERStartStopRequest and
NotifyDERStartStopResponse.

The request goes from the Charging Station to the CSMS. It reports that a DER
control starts or stops.

NotifyDERStartStopResponse (section 1.48.2): "This message has no fields."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
controlId, err := types.NewIdentifierString36("example")
if err != nil {
    fmt.Println(err)

    return
}

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifyderstartstop.NewRequest(
    notifyderstartstop.RequestFields{
        ControlId:     controlId,
        Started:       true,
        Timestamp:     timestamp,
        SupersededIds: nil,
        CustomData:    nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("controlId:", request.ControlId())
fmt.Println("timestamp:", request.Timestamp())
```

Output:

```text
controlId: example
timestamp: 2026-01-02T03:04:05Z
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ControlId` | `types.IdentifierString36` | ControlId is controlId, identifierString\[0..36\], 1..1. Spec: "Required. Id of the started or stopped DER control. Corresponds to the controlId of the SetDERControlRequest." |
| `Started` | `bool` | Started is started, boolean, 1..1. Spec: "Required. True if DER control has started. False if it has ended." |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Time of start or end of event." |
| `SupersededIds` | `[]types.IdentifierString36` | SupersededIds is supersededIds, identifierString\[0..36\], 0..24. Spec: "Optional. List of controlIds that are superseded as a result of this control starting." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#Request) | Request is the OCPP 2.1 NotifyDERStartStopRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#NewRequest) | NewRequest returns the NotifyDERStartStopRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#RequestFields) | RequestFields holds the fields of a NotifyDERStartStopRequest message (section 1.48.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#Response) | Response is the OCPP 2.1 NotifyDERStartStopResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#NewResponse) | NewResponse returns the NotifyDERStartStopResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop#ResponseFields) | ResponseFields holds the fields of a NotifyDERStartStopResponse message (section 1.48.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderstartstop).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
