# batteryswap

```go
import "github.com/evcorehq/ocpp21messages/batteryswap"
```

Package batteryswap implements the OCPP 2.1 BatterySwap message (Part 2,
Messages, section 1.4): BatterySwapRequest and BatterySwapResponse.

The request goes from the Charging Station to the CSMS. It reports the batteries
that go in and out of a battery swap station.

BatterySwapRequest (section 1.4.1): "(2.1) Message sent by Charging Station when
a battery is swapped in or out of a battery swap station."

BatterySwapResponse (section 1.4.2): "(2.1) Empty response by CSMS to confirm
receipt of BatterySwapRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    requestIdNumber = 1
    evseIdNumber    = 1
)

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

idToken, err := types.NewIdentifierString255("04A1B2C3")
if err != nil {
    fmt.Println(err)

    return
}

typ, err := types.NewString20("ISO14443")
if err != nil {
    fmt.Println(err)

    return
}

idToken2, err := types.NewIdTokenType(types.IdTokenTypeFields{
    IdToken:        idToken,
    Type:           typ,
    AdditionalInfo: nil,
    CustomData:     nil,
})
if err != nil {
    fmt.Println(err)

    return
}

evseId, err := types.NewInteger(evseIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

serialNumber, err := types.NewString50("example")
if err != nil {
    fmt.Println(err)

    return
}

soC, err := types.NewDecimal("1")
if err != nil {
    fmt.Println(err)

    return
}

soH, err := types.NewDecimal("1")
if err != nil {
    fmt.Println(err)

    return
}

batteryData, err := types.NewBatteryDataType(types.BatteryDataTypeFields{
    EvseId:         evseId,
    SerialNumber:   serialNumber,
    SoC:            soC,
    SoH:            soH,
    ProductionDate: nil,
    VendorInfo:     nil,
    CustomData:     nil,
})
if err != nil {
    fmt.Println(err)

    return
}

request, err := batteryswap.NewRequest(batteryswap.RequestFields{
    EventType:   types.BatterySwapEventEnumTypeBatteryIn,
    RequestId:   requestId,
    IdToken:     idToken2,
    BatteryData: []types.BatteryDataType{batteryData},
    CustomData:  nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("eventType:", request.EventType())
fmt.Println("requestId:", request.RequestId())
fmt.Println("idToken:", request.IdToken())
```

Output:

```text
eventType: BatteryIn
requestId: 1
idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EventType` | `types.BatterySwapEventEnumType` | EventType is eventType, [types.BatterySwapEventEnumType], 1..1. Spec: "Required. Battery in/out" |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. RequestId to correlate BatteryIn/Out events and optional RequestBatterySwapRequest." |
| `IdToken` | `types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. Id token of EV Driver" |
| `BatteryData` | `[]types.BatteryDataType` | BatteryData is batteryData, [types.BatteryDataType], 1..\*. Spec: "Required. Info on batteries inserted or taken out." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#Request) | Request is the OCPP 2.1 BatterySwapRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#NewRequest) | NewRequest returns the BatterySwapRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#RequestFields) | RequestFields holds the fields of a BatterySwapRequest message (section 1.4.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#Response) | Response is the OCPP 2.1 BatterySwapResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#NewResponse) | NewResponse returns the BatterySwapResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap#ResponseFields) | ResponseFields holds the fields of a BatterySwapResponse message (section 1.4.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/batteryswap).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.BatteryDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#BatteryDataType
[types.BatterySwapEventEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#BatterySwapEventEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
