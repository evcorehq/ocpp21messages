# notifyevchargingschedule

```go
import "github.com/evcorehq/ocpp21messages/notifyevchargingschedule"
```

Package notifyevchargingschedule implements the OCPP 2.1
NotifyEVChargingSchedule message (Part 2, Messages, section 1.51):
NotifyEVChargingScheduleRequest and NotifyEVChargingScheduleResponse.

The request goes from the Charging Station to the CSMS. It passes on the
charging schedule that the vehicle plans.

NotifyEVChargingScheduleRequest (section 1.51.1): "The Charging Station uses
this message to communicate the charging schedule as calculated by the EV to the
CSMS."

NotifyEVChargingScheduleResponse (section 1.51.2): "Response to a
NotifyEVChargingScheduleRequest message."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    evseIdNumber      = 1
    idNumber          = 1
    startPeriodNumber = 1
)

timeBase, err := types.NewDateTime("2026-01-02T03:04:05Z")
if err != nil {
    fmt.Println(err)

    return
}

evseId, err := types.NewInteger(evseIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

startPeriod, err := types.NewInteger(startPeriodNumber)
if err != nil {
    fmt.Println(err)

    return
}

chargingSchedulePeriod, err := types.NewChargingSchedulePeriodType(
    types.ChargingSchedulePeriodTypeFields{
        StartPeriod:            startPeriod,
        Limit:                  nil,
        LimitL2:                nil,
        LimitL3:                nil,
        NumberPhases:           nil,
        PhaseToUse:             nil,
        DischargeLimit:         nil,
        DischargeLimitL2:       nil,
        DischargeLimitL3:       nil,
        Setpoint:               nil,
        SetpointL2:             nil,
        SetpointL3:             nil,
        SetpointReactive:       nil,
        SetpointReactiveL2:     nil,
        SetpointReactiveL3:     nil,
        PreconditioningRequest: nil,
        EvseSleep:              nil,
        V2xBaseline:            nil,
        OperationMode:          nil,
        V2xFreqWattCurve:       nil,
        V2xSignalWattCurve:     nil,
        CustomData:             nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

chargingSchedule, err := types.NewChargingScheduleType(
    types.ChargingScheduleTypeFields{
        Id:               idValue,
        StartSchedule:    nil,
        Duration:         nil,
        ChargingRateUnit: types.ChargingRateUnitEnumTypeW,
        MinChargingRate:  nil,
        PowerTolerance:   nil,
        SignatureId:      nil,
        DigestValue:      nil,
        UseLocalTime:     nil,
        RandomizedDelay:  nil,
        SalesTariff:      nil,
        ChargingSchedulePeriod: []types.ChargingSchedulePeriodType{
            chargingSchedulePeriod,
        },
        AbsolutePriceSchedule: nil,
        PriceLevelSchedule:    nil,
        LimitAtSoC:            nil,
        CustomData:            nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := notifyevchargingschedule.NewRequest(
    notifyevchargingschedule.RequestFields{
        TimeBase:                   timeBase,
        EvseId:                     evseId,
        SelectedChargingScheduleId: nil,
        PowerToleranceAcceptance:   nil,
        ChargingSchedule:           chargingSchedule,
        CustomData:                 nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("timeBase:", request.TimeBase())
fmt.Println("evseId:", request.EvseId())
fmt.Println("chargingSchedule:", request.ChargingSchedule())
```

Output:

```text
timeBase: 2026-01-02T03:04:05Z
evseId: 1
chargingSchedule: ChargingScheduleType{id: 1, chargingRateUnit: W, chargingSchedulePeriod: [1 item]}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `TimeBase` | `types.DateTime` | TimeBase is timeBase, dateTime, 1..1. Spec: "Required. Periods contained in the charging profile are relative to this point in time." |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 1 \<= val, 1..1. Spec: "Required. The charging schedule contained in this notification applies to an EVSE. EvseId must be > 0." |
| `SelectedChargingScheduleId` | `*types.Integer` | SelectedChargingScheduleId is selectedChargingScheduleId, integer, 0 \<= val, 0..1. Spec: "Optional. (2.1) Id of the chargingSchedule that EV selected from the provided ChargingProfile." |
| `PowerToleranceAcceptance` | `*bool` | PowerToleranceAcceptance is powerToleranceAcceptance, boolean, 0..1. Spec: "Optional. (2.1) True when power tolerance is accepted by EV. This value is taken from EVPowerProfile.PowerToleranceAcceptance in the ISO 15118-20 PowerDeliverReq message.." |
| `ChargingSchedule` | `types.ChargingScheduleType` | ChargingSchedule is chargingSchedule, [types.ChargingScheduleType], 1..1. Spec: "Required. Planned energy consumption of the EV over time. Always relative to timeBase." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Returns whether the CSMS has been able to process the message successfully. It does not imply any approval of the charging schedule." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#Request) | Request is the OCPP 2.1 NotifyEVChargingScheduleRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#NewRequest) | NewRequest returns the NotifyEVChargingScheduleRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#RequestFields) | RequestFields holds the fields of a NotifyEVChargingScheduleRequest message (section 1.51.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#Response) | Response is the OCPP 2.1 NotifyEVChargingScheduleResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#NewResponse) | NewResponse returns the NotifyEVChargingScheduleResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule#ResponseFields) | ResponseFields holds the fields of a NotifyEVChargingScheduleResponse message (section 1.51.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/notifyevchargingschedule).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingScheduleType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingScheduleType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
