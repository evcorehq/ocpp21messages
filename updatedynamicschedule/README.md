# updatedynamicschedule

```go
import "github.com/evcorehq/ocpp21messages/updatedynamicschedule"
```

Package updatedynamicschedule implements the OCPP 2.1 UpdateDynamicSchedule
message (Part 2, Messages, section 1.88): UpdateDynamicScheduleRequest and
UpdateDynamicScheduleResponse.

The request goes from the CSMS to the Charging Station. It gives new values for
a dynamic charging schedule.

UpdateDynamicScheduleRequest (section 1.88.1): "(2.1) This message is used to
update a setpoint or limit in a dynamic charging profile. Id of dynamic charging
profile to update."

UpdateDynamicScheduleResponse (section 1.88.2): "(2.1) Returns whether the
Charging Station has been able to process the message successfully."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    chargingProfileIdNumber = 1
)

chargingProfileId, err := types.NewInteger(chargingProfileIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

chargingScheduleUpdate, err := types.NewChargingScheduleUpdateType(
    types.ChargingScheduleUpdateTypeFields{
        Limit:              nil,
        LimitL2:            nil,
        LimitL3:            nil,
        DischargeLimit:     nil,
        DischargeLimitL2:   nil,
        DischargeLimitL3:   nil,
        Setpoint:           nil,
        SetpointL2:         nil,
        SetpointL3:         nil,
        SetpointReactive:   nil,
        SetpointReactiveL2: nil,
        SetpointReactiveL3: nil,
        CustomData:         nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := updatedynamicschedule.NewRequest(
    updatedynamicschedule.RequestFields{
        ChargingProfileId: chargingProfileId,
        ScheduleUpdate:    chargingScheduleUpdate,
        CustomData:        nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("chargingProfileId:", request.ChargingProfileId())
fmt.Println("scheduleUpdate:", request.ScheduleUpdate())
```

Output:

```text
chargingProfileId: 1
scheduleUpdate: ChargingScheduleUpdateType{}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ChargingProfileId` | `types.Integer` | ChargingProfileId is chargingProfileId, integer, 1..1. Spec: "Required. Id of charging profile to update." |
| `ScheduleUpdate` | `types.ChargingScheduleUpdateType` | ScheduleUpdate is scheduleUpdate, [types.ChargingScheduleUpdateType], 1..1. Spec: "Required. Updated values for charging schedule period." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ChargingProfileStatusEnumType` | Status is status, [types.ChargingProfileStatusEnumType], 1..1. Spec: "Required. Returns whether message was processed successfully." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status info." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#Request) | Request is the OCPP 2.1 UpdateDynamicScheduleRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#NewRequest) | NewRequest returns the UpdateDynamicScheduleRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#RequestFields) | RequestFields holds the fields of an UpdateDynamicScheduleRequest message (section 1.88.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#Response) | Response is the OCPP 2.1 UpdateDynamicScheduleResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#NewResponse) | NewResponse returns the UpdateDynamicScheduleResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule#ResponseFields) | ResponseFields holds the fields of an UpdateDynamicScheduleResponse message (section 1.88.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/updatedynamicschedule).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingProfileStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileStatusEnumType
[types.ChargingScheduleUpdateType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingScheduleUpdateType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
