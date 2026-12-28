# setchargingprofile

```go
import "github.com/evcorehq/ocpp21messages/setchargingprofile"
```

Package setchargingprofile implements the OCPP 2.1 SetChargingProfile message
(Part 2, Messages, section 1.73): SetChargingProfileRequest and
SetChargingProfileResponse.

The request goes from the CSMS to the Charging Station. It sets a charging
profile on an EVSE.

SetChargingProfileRequest (section 1.73.1): "This contains the field definition
of the SetChargingProfileRequest PDU sent by the CSMS to the Charging Station.
The CSMS uses this message to send charging profiles to a Charging Station."

SetChargingProfileResponse (section 1.73.2): "This contains the field definition
of the SetChargingProfileResponse PDU sent by the Charging Station to the CSMS
in response to SetChargingProfileRequest PDU."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    evseIdNumber      = 1
    idNumber          = 1
    stackLevelNumber  = 1
    idNumber2         = 1
    startPeriodNumber = 1
)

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

stackLevel, err := types.NewInteger(stackLevelNumber)
if err != nil {
    fmt.Println(err)

    return
}

profilePurpose := types.ChargingProfilePurposeEnumTypeTxDefaultProfile

chargingProfileKind := types.ChargingProfileKindEnumTypeAbsolute

idValue2, err := types.NewInteger(idNumber2)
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
        Id:               idValue2,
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

chargingProfile, err := types.NewChargingProfileType(
    types.ChargingProfileTypeFields{
        Id:                          idValue,
        StackLevel:                  stackLevel,
        ChargingProfilePurpose:      profilePurpose,
        ChargingProfileKind:         chargingProfileKind,
        RecurrencyKind:              nil,
        ValidFrom:                   nil,
        ValidTo:                     nil,
        TransactionId:               nil,
        MaxOfflineDuration:          nil,
        InvalidAfterOfflineDuration: nil,
        DynUpdateInterval:           nil,
        DynUpdateTime:               nil,
        PriceScheduleSignature:      nil,
        ChargingSchedule: []types.ChargingScheduleType{
            chargingSchedule,
        },
        CustomData: nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := setchargingprofile.NewRequest(
    setchargingprofile.RequestFields{
        EvseId:          evseId,
        ChargingProfile: chargingProfile,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("evseId:", request.EvseId())
fmt.Println("chargingProfile:", request.ChargingProfile())
```

Output:

```text
evseId: 1
chargingProfile: ChargingProfileType{id: 1, stackLevel: 1, chargingProfilePurpose: TxDefaultProfile, chargingProfileKind: Absolute, chargingSchedule: [1 item]}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. For TxDefaultProfile an evseId=0 applies the profile to each individual evse. For ChargingStationMaxProfile and ChargingStationExternalConstraints an evseId=0 contains an overal limit for the whole Charging Station." |
| `ChargingProfile` | `types.ChargingProfileType` | ChargingProfile is chargingProfile, [types.ChargingProfileType], 1..1. Spec: "Required. The charging profile to be set at the Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ChargingProfileStatusEnumType` | Status is status, [types.ChargingProfileStatusEnumType], 1..1. Spec: "Required. Returns whether the Charging Station has been able to process the message successfully. This does not guarantee the schedule will be followed to the letter. There might be other constraints the Charging Station may need to take into account." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#Request) | Request is the OCPP 2.1 SetChargingProfileRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#NewRequest) | NewRequest returns the SetChargingProfileRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#RequestFields) | RequestFields holds the fields of a SetChargingProfileRequest message (section 1.73.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#Response) | Response is the OCPP 2.1 SetChargingProfileResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#NewResponse) | NewResponse returns the SetChargingProfileResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile#ResponseFields) | ResponseFields holds the fields of a SetChargingProfileResponse message (section 1.73.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/setchargingprofile).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingProfileStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileStatusEnumType
[types.ChargingProfileType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
