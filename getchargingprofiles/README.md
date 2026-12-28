# getchargingprofiles

```go
import "github.com/evcorehq/ocpp21messages/getchargingprofiles"
```

Package getchargingprofiles implements the OCPP 2.1 GetChargingProfiles message
(Part 2, Messages, section 1.27): GetChargingProfilesRequest and
GetChargingProfilesResponse.

The request goes from the CSMS to the Charging Station. It asks for the charging
profiles that the station holds.

GetChargingProfilesRequest (section 1.27.1): "The message
GetChargingProfilesRequest can be used by the CSMS to request installed charging
profiles from the Charging Station. The charging profiles will then be reported
by the Charging Station via ReportChargingProfilesRequest messages."

GetChargingProfilesResponse (section 1.27.2): "This contains the field
definition of the GetChargingProfilesResponse PDU sent by the Charging Station
to the CSMS in response to a GetChargingProfilesRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    requestIdNumber = 1
)

requestId, err := types.NewInteger(requestIdNumber)
if err != nil {
    fmt.Println(err)

    return
}

chargingProfileCriterion, err := types.NewChargingProfileCriterionType(
    types.ChargingProfileCriterionTypeFields{
        ChargingProfilePurpose: nil,
        StackLevel:             nil,
        ChargingProfileId:      nil,
        ChargingLimitSource:    nil,
        CustomData:             nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := getchargingprofiles.NewRequest(
    getchargingprofiles.RequestFields{
        RequestId:       requestId,
        EvseId:          nil,
        ChargingProfile: chargingProfileCriterion,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
fmt.Println("chargingProfile:", request.ChargingProfile())
```

Output:

```text
requestId: 1
chargingProfile: ChargingProfileCriterionType{}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. Reference identification that is to be used by the Charging Station in the ReportChargingProfilesRequest when provided." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. For which EVSE installed charging profiles SHALL be reported. If 0, only charging profiles installed on the Charging Station itself (the grid connection) SHALL be reported. If omitted, all installed charging profiles SHALL be reported. Reported charging profiles SHALL match the criteria in field chargingProfile." |
| `ChargingProfile` | `types.ChargingProfileCriterionType` | ChargingProfile is chargingProfile, [types.ChargingProfileCriterionType], 1..1. Spec: "Required. Specifies the charging profile." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GetChargingProfileStatusEnumType` | Status is status, [types.GetChargingProfileStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station is able to process this request and will send ReportChargingProfilesRequest messages." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#Request) | Request is the OCPP 2.1 GetChargingProfilesRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#NewRequest) | NewRequest returns the GetChargingProfilesRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#RequestFields) | RequestFields holds the fields of a GetChargingProfilesRequest message (section 1.27.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#Response) | Response is the OCPP 2.1 GetChargingProfilesResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#NewResponse) | NewResponse returns the GetChargingProfilesResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles#ResponseFields) | ResponseFields holds the fields of a GetChargingProfilesResponse message (section 1.27.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getchargingprofiles).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingProfileCriterionType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileCriterionType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GetChargingProfileStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetChargingProfileStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
