# afrrsignal

```go
import "github.com/evcorehq/ocpp21messages/afrrsignal"
```

Package afrrsignal implements the OCPP 2.1 AFRRSignal message (Part 2, Messages,
section 1.2): AFRRSignalRequest and AFRRSignalResponse.

The request goes from the CSMS to the Charging Station. It passes on an
automatic frequency restoration reserve (aFRR) signal.

AFRRSignalRequest (section 1.2.1): "(2.1) This message passes an aFRR signal on
to the charging station. Charging station uses the value of signal to select a
matching power value from the v2xSignalWattCurve in the ChargingSchedulePeriod."

AFRRSignalResponse (section 1.2.2): "(2.1) Response stating whether signal was
accepted. Response will be Accepted if a v2xSignalWattCurve\_ element exists in
the ChargingSchedulePeriodType for that point in time."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    signalNumber = 1
)

timestamp, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

signal, err := types.NewInteger(signalNumber)
if err != nil {
    fmt.Println(err)

    return
}

request := afrrsignal.NewRequest(afrrsignal.RequestFields{
    Timestamp:  timestamp,
    Signal:     signal,
    CustomData: nil,
})

fmt.Println("timestamp:", request.Timestamp())
fmt.Println("signal:", request.Signal())
```

Output:

```text
timestamp: 2026-01-02T03:04:05Z
signal: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Timestamp` | `types.DateTime` | Timestamp is timestamp, dateTime, 1..1. Spec: "Required. Time when signal becomes active." |
| `Signal` | `types.Integer` | Signal is signal, integer, 1..1. Spec: "Required. Value of signal in v2xSignalWattCurve." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Additional information on status." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#Request) | Request is the OCPP 2.1 AFRRSignalRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#NewRequest) | NewRequest returns the AFRRSignalRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#RequestFields) | RequestFields holds the fields of an AFRRSignalRequest message (section 1.2.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#Response) | Response is the OCPP 2.1 AFRRSignalResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#NewResponse) | NewResponse returns the AFRRSignalResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal#ResponseFields) | ResponseFields holds the fields of an AFRRSignalResponse message (section 1.2.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/afrrsignal).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
