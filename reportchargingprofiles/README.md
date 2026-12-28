# reportchargingprofiles

```go
import "github.com/evcorehq/ocpp21messages/reportchargingprofiles"
```

Package reportchargingprofiles implements the OCPP 2.1 ReportChargingProfiles
message (Part 2, Messages, section 1.63): ReportChargingProfilesRequest and
ReportChargingProfilesResponse.

The request goes from the Charging Station to the CSMS. It sends the charging
profiles that GetChargingProfiles asked for.

ReportChargingProfilesRequest (section 1.63.1): "Reports charging profiles
installed in the Charging Station, as requested via a GetChargingProfilesRequest
message. The charging profile report can be split over multiple
ReportChargingProfilesRequest messages, this can be because charging profiles
for different charging sources need to be reported, or because there is just to
much data for one message."

ReportChargingProfilesResponse (section 1.63.2): "The
ReportChargingProfilesResponse message is sent by the CSMS to the Charging
Station in response to a ReportChargingProfilesRequest. No fields are defined."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    requestIdNumber   = 1
    evseIdNumber      = 1
    idNumber          = 1
    stackLevelNumber  = 1
    idNumber2         = 1
    startPeriodNumber = 1
)

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

chargingLimitSource, err := types.NewString20("example")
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

request, err := reportchargingprofiles.NewRequest(
    reportchargingprofiles.RequestFields{
        RequestId:           requestId,
        ChargingLimitSource: chargingLimitSource,
        Tbc:                 nil,
        EvseId:              evseId,
        ChargingProfile:     []types.ChargingProfileType{chargingProfile},
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
fmt.Println("chargingLimitSource:", request.ChargingLimitSource())
fmt.Println("evseId:", request.EvseId())
```

Output:

```text
requestId: 1
chargingLimitSource: example
evseId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. Id used to match the GetChargingProfilesRequest message with the resulting ReportChargingProfilesRequest messages. When the CSMS provided a requestId in the GetChargingProfilesRequest, this field SHALL contain the same value." |
| `ChargingLimitSource` | `types.String20` | ChargingLimitSource is chargingLimitSource, string\[0..20\], 1..1. Spec: "Required. Source that has installed this charging profile. Values defined in Appendix as ChargingLimitSourceEnumStringType." |
| `Tbc` | `*bool` | Tbc is tbc, boolean, 0..1. Spec: "Optional. To Be Continued. Default value when omitted: false. false indicates that there are no further messages as part of this report." |
| `EvseId` | `types.Integer` | EvseId is evseId, integer, 0 \<= val, 1..1. Spec: "Required. The evse to which the charging profile applies. If evseId = 0, the message contains an overall limit for the Charging Station." |
| `ChargingProfile` | `[]types.ChargingProfileType` | ChargingProfile is chargingProfile, [types.ChargingProfileType], 1..\*. Spec: "Required. The charging profile as configured in the Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#Request) | Request is the OCPP 2.1 ReportChargingProfilesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#NewRequest) | NewRequest returns the ReportChargingProfilesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#RequestFields) | RequestFields holds the fields of a ReportChargingProfilesRequest message (section 1.63.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#Response) | Response is the OCPP 2.1 ReportChargingProfilesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#NewResponse) | NewResponse returns the ReportChargingProfilesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles#ResponseFields) | ResponseFields holds the fields of a ReportChargingProfilesResponse message (section 1.63.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reportchargingprofiles).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingProfileType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
