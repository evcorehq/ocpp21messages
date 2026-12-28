# clearchargingprofile

```go
import "github.com/evcorehq/ocpp21messages/clearchargingprofile"
```

Package clearchargingprofile implements the OCPP 2.1 ClearChargingProfile
message (Part 2, Messages, section 1.11): ClearChargingProfileRequest and
ClearChargingProfileResponse.

The request goes from the CSMS to the Charging Station. It removes charging
profiles.

ClearChargingProfileRequest (section 1.11.1): "This contains the field
definition of the ClearChargingProfileRequest PDU sent by the CSMS to the
Charging Station. The CSMS can use this message to clear (remove) either a
specific charging profile (denoted by id) or a selection of charging profiles
that match with the values of the optional evse, stackLevel and
ChargingProfilePurpose fields."

ClearChargingProfileResponse (section 1.11.2): "This contains the field
definition of the ClearChargingProfileResponse PDU sent by the Charging Station
to the CSMS in response to a ClearChargingProfileRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request := clearchargingprofile.NewRequest(
    clearchargingprofile.RequestFields{
        ChargingProfileId:       nil,
        ChargingProfileCriteria: nil,
        CustomData:              nil,
    },
)

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `ChargingProfileId` | `*types.Integer` | ChargingProfileId is chargingProfileId, integer, 0..1. Spec: "Optional. The Id of the charging profile to clear." |
| `ChargingProfileCriteria` | `*types.ClearChargingProfileType` | ChargingProfileCriteria is chargingProfileCriteria, [types.ClearChargingProfileType], 0..1. Spec: "Optional. Specifies the charging profile." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ClearChargingProfileStatusEnumType` | Status is status, [types.ClearChargingProfileStatusEnumType], 1..1. Spec: "Required. Indicates if the Charging Station was able to execute the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#Request) | Request is the OCPP 2.1 ClearChargingProfileRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#NewRequest) | NewRequest returns the ClearChargingProfileRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#RequestFields) | RequestFields holds the fields of a ClearChargingProfileRequest message (section 1.11.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#Response) | Response is the OCPP 2.1 ClearChargingProfileResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#NewResponse) | NewResponse returns the ClearChargingProfileResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile#ResponseFields) | ResponseFields holds the fields of a ClearChargingProfileResponse message (section 1.11.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/clearchargingprofile).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ClearChargingProfileStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ClearChargingProfileStatusEnumType
[types.ClearChargingProfileType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ClearChargingProfileType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
