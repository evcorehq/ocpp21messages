# notifyevent

```go
import "github.com/evcorehq/ocpp21messages/notifyevent"
```

Package notifyevent implements the OCPP 2.1 NotifyEvent message (Part 2,
Messages, section 1.52): NotifyEventRequest and NotifyEventResponse.

The request goes from the Charging Station to the CSMS. It reports events of the
device model and its monitors.

NotifyEventRequest (section 1.52.1): "This contains the field definition of the
NotifyEventRequest PDU sent by the Charging Station to the CSMS."

NotifyEventResponse (section 1.52.2): "Response to NotifyEventRequest. No fields
are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    seqNoNumber   = 1
    eventIdNumber = 1
)

generatedAt, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

seqNo, err := types.NewInteger(seqNoNumber)
if err != nil {
    fmt.Println(err)

    return
}

eventId, err := types.NewInteger(eventIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

actualValue, err := types.NewString2500("example")
if err != nil {
    fmt.Println(err)

    return
}

notificationType := types.EventNotificationEnumTypeHardWiredNotification

name, err := types.NewIdentifierString50("example")
if err != nil {
    fmt.Println(err)

    return
}

component, err := types.NewComponentType(types.ComponentTypeFields{
    Name:       name,
    Instance:   nil,
    Evse:       nil,
    CustomData: nil,
})
if err != nil {
    fmt.Println(err)

    return
}

name2, err := types.NewIdentifierString50("example")
if err != nil {
    fmt.Println(err)

    return
}

variable := types.NewVariableType(types.VariableTypeFields{
    Name:       name2,
    Instance:   nil,
    CustomData: nil,
})

eventData, err := types.NewEventDataType(types.EventDataTypeFields{
    EventId:               eventId,
    Timestamp:             timestamp,
    Trigger:               types.EventTriggerEnumTypeAlerting,
    Cause:                 nil,
    ActualValue:           actualValue,
    TechCode:              nil,
    TechInfo:              nil,
    Cleared:               nil,
    TransactionId:         nil,
    VariableMonitoringId:  nil,
    EventNotificationType: notificationType,
    Severity:              nil,
    Component:             component,
    Variable:              variable,
    CustomData:            nil,
})
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifyevent.NewRequest(notifyevent.RequestFields{
    GeneratedAt: generatedAt,
    Tbc:         nil,
    SeqNo:       seqNo,
    EventData:   []types.EventDataType{eventData},
    CustomData:  nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("generatedAt:", request.GeneratedAt())
fmt.Println("seqNo:", request.SeqNo())
```

Output:

```text
generatedAt: 2026-01-02T03:04:05Z
seqNo: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `GeneratedAt` | `types.DateTime` | GeneratedAt is generatedAt, dateTime, 1..1. Spec: "Required. Timestamp of the moment this message was generated at the Charging Station." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. 'to be continued' indicator. Indicates whether another part of the report follows in an upcoming notifyEventRequest message. Default value when omitted is false." |
| `SeqNo` | `types.Integer` | SeqNo is seqNo, integer, 0 \<= val, 1..1. Spec: "Required. Sequence number of this message. First message starts at 0." |
| `EventData` | `[]types.EventDataType` | EventData is eventData, [types.EventDataType], 1..\*. Spec: "Required. List of EventData. An EventData element contains only the Component, Variable and VariableMonitoring data that caused the event. The list of EventData will usally contain one eventData element, but the Charging Station may decide to group multiple events in one notification. For example, when multiple events triggered at the same time." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#Request) | Request is the OCPP 2.1 NotifyEventRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#NewRequest) | NewRequest returns the NotifyEventRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#RequestFields) | RequestFields holds the fields of a NotifyEventRequest message (section 1.52.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#Response) | Response is the OCPP 2.1 NotifyEventResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#NewResponse) | NewResponse returns the NotifyEventResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent#ResponseFields) | ResponseFields holds the fields of a NotifyEventResponse message (section 1.52.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevent).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.EventDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EventDataType
