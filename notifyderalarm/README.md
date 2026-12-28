# notifyderalarm

```go
import "github.com/evcorehq/ocpp21messages/notifyderalarm"
```

Package notifyderalarm implements the OCPP 2.1 NotifyDERAlarm message (Part 2,
Messages, section 1.47): NotifyDERAlarmRequest and NotifyDERAlarmResponse.

The request goes from the Charging Station to the CSMS. It reports that a DER
alarm starts or ends.

NotifyDERAlarmResponse (section 1.47.2): "This message has no fields."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifyderalarm.NewRequest(notifyderalarm.RequestFields{
    ControlType:    types.DERControlEnumTypeEnterService,
    GridEventFault: nil,
    AlarmEnded:     nil,
    Timestamp:      timestamp,
    ExtraInfo:      nil,
    CustomData:     nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("controlType:", request.ControlType())
fmt.Println("timestamp:", request.Timestamp())
```

Output:

```text
controlType: EnterService
timestamp: 2026-01-02T03:04:05Z
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ControlType` | `types.DERControlEnumType` | ControlType is controlType, [types.DERControlEnumType], 1..1. Spec: "Required. Name of DER control, e.g. LFMustTrip" |
| `GridEventFault` | `*types.GridEventFaultEnumType` | GridEventFault is gridEventFault, [types.GridEventFaultEnumType], 0..1. Spec: "Optional. Type of grid event that caused this" |
| `AlarmEnded` | `*bool` | AlarmEnded is alarmEnded, boolean, 0..1. Spec: "Optional. True when error condition has ended. Absent or false when alarm has started." |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Time of start or end of alarm." |
| `ExtraInfo` | `*types.String200` | ExtraInfo is extraInfo, string\[0..200\], 0..1. Spec: "Optional. Optional info provided by EV." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#Request) | Request is the OCPP 2.1 NotifyDERAlarmRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#NewRequest) | NewRequest returns the NotifyDERAlarmRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#RequestFields) | RequestFields holds the fields of a NotifyDERAlarmRequest message (section 1.47.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#Response) | Response is the OCPP 2.1 NotifyDERAlarmResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#NewResponse) | NewResponse returns the NotifyDERAlarmResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm#ResponseFields) | ResponseFields holds the fields of a NotifyDERAlarmResponse message (section 1.47.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyderalarm).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DERControlEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DERControlEnumType
[types.GridEventFaultEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GridEventFaultEnumType
