# pulldynamicscheduleupdate

```go
import "github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate"
```

Package pulldynamicscheduleupdate implements the OCPP 2.1
PullDynamicScheduleUpdate message (Part 2, Messages, section 1.62):
PullDynamicScheduleUpdateRequest and PullDynamicScheduleUpdateResponse.

The request goes from the Charging Station to the CSMS. It asks for new values
of a dynamic charging schedule.

PullDynamicScheduleUpdateRequest (section 1.62.1): "(2.1) This message is sent
by a Charging Station to request an update of setpoints and/or limits of the
charging profile with given chargingProfileId."

PullDynamicScheduleUpdateResponse (section 1.62.2): "(2.1) If no data can be
provided by CSMS, then the response will only contain status."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#hdr-Messages)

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

request := pulldynamicscheduleupdate.NewRequest(
    pulldynamicscheduleupdate.RequestFields{
        ChargingProfileId: chargingProfileId,
        CustomData:        nil,
    },
)

fmt.Println("chargingProfileId:", request.ChargingProfileId())
```

Output:

```text
chargingProfileId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ChargingProfileId` | `types.Integer` | ChargingProfileId is chargingProfileId, integer, 1..1. Spec: "Required. Id of charging profile to update." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ChargingProfileStatusEnumType` | Status is status, [types.ChargingProfileStatusEnumType], 1..1. Spec: "Required. Result of request." |
| `ScheduleUpdate` | `*types.ChargingScheduleUpdateType` | ScheduleUpdate is scheduleUpdate, [types.ChargingScheduleUpdateType], 0..1. Spec: "Optional. Updated charging schedule period values." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Additional info about status" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#Request) | Request is the OCPP 2.1 PullDynamicScheduleUpdateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#NewRequest) | NewRequest returns the PullDynamicScheduleUpdateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#RequestFields) | RequestFields holds the fields of a PullDynamicScheduleUpdateRequest message (section 1.62.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#Response) | Response is the OCPP 2.1 PullDynamicScheduleUpdateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#NewResponse) | NewResponse returns the PullDynamicScheduleUpdateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate#ResponseFields) | ResponseFields holds the fields of a PullDynamicScheduleUpdateResponse message (section 1.62.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/pulldynamicscheduleupdate).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingProfileStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileStatusEnumType
[types.ChargingScheduleUpdateType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingScheduleUpdateType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
