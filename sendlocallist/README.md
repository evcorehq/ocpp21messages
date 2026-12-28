# sendlocallist

```go
import "github.com/evcorehq/ocpp21messages/sendlocallist"
```

Package sendlocallist implements the OCPP 2.1 SendLocalList message (Part 2,
Messages, section 1.72): SendLocalListRequest and SendLocalListResponse.

The request goes from the CSMS to the Charging Station. It sends the Local
Authorization List, whole or as changes.

SendLocalListRequest (section 1.72.1): "This contains the field definition of
the SendLocalListRequest PDU sent by the CSMS to the Charging Station. If no
(empty) localAuthorizationList is given and the updateType is Full, all IdTokens
are removed from the list. Requesting a Differential update without or with
empty localAuthorizationList will have no effect on the list. All IdTokens in
the localAuthorizationList MUST be unique, no duplicate values are allowed."

SendLocalListResponse (section 1.72.2): "This contains the field definition of
the SendLocalListResponse PDU sent by the Charging Station to the CSMS in
response to SendLocalListRequest PDU."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    versionNumberNumber = 1
)

versionNumber, err := types.NewInteger(versionNumberNumber)
if err != nil {
    fmt.Println(err)

    return
}

request, err := sendlocallist.NewRequest(sendlocallist.RequestFields{
    VersionNumber:          versionNumber,
    UpdateType:             types.UpdateEnumTypeDifferential,
    LocalAuthorizationList: nil,
    CustomData:             nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("versionNumber:", request.VersionNumber())
fmt.Println("updateType:", request.UpdateType())
```

Output:

```text
versionNumber: 1
updateType: Differential
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `VersionNumber` | `types.Integer` | VersionNumber is versionNumber, integer, 1..1. Spec: "Required. In case of a full update this is the version number of the full list. In case of a differential update it is the version number of the list after the update has been applied." |
| `UpdateType` | `types.UpdateEnumType` | UpdateType is updateType, [types.UpdateEnumType], 1..1. Spec: "Required. This contains the type of update (full or differential) of this request." |
| `LocalAuthorizationList` | `[]types.AuthorizationData` | LocalAuthorizationList is localAuthorizationList, [types.AuthorizationData], 0..\*. Spec: "Optional. This contains the Local Authorization List entries." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.SendLocalListStatusEnumType` | Status is status, [types.SendLocalListStatusEnumType], 1..1. Spec: "Required. This indicates whether the Charging Station has successfully received and applied the update of the Local Authorization List." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#Request) | Request is the OCPP 2.1 SendLocalListRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#NewRequest) | NewRequest returns the SendLocalListRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#RequestFields) | RequestFields holds the fields of a SendLocalListRequest message (section 1.72.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#Response) | Response is the OCPP 2.1 SendLocalListResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#NewResponse) | NewResponse returns the SendLocalListResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist#ResponseFields) | ResponseFields holds the fields of a SendLocalListResponse message (section 1.72.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/sendlocallist).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.AuthorizationData]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#AuthorizationData
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.SendLocalListStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#SendLocalListStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
[types.UpdateEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#UpdateEnumType
