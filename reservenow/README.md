# reservenow

```go
import "github.com/evcorehq/ocpp21messages/reservenow"
```

Package reservenow implements the OCPP 2.1 ReserveNow message (Part 2, Messages,
section 1.69): ReserveNowRequest and ReserveNowResponse.

The request goes from the CSMS to the Charging Station. It reserves an EVSE for
an identifier.

ReserveNowRequest (section 1.69.1): "This contains the field definition of the
ReserveNowRequest PDU sent by the CSMS to the Charging Station."

ReserveNowResponse (section 1.69.2): "This contains the field definition of the
ReserveNowResponse PDU sent by the Charging Station to the CSMS in response to
ReserveNowRequest PDU."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    idNumber = 1
)

idValue, err := types.NewInteger(idNumber)
if err != nil {
    fmt.Println(err)

    return
}

expiryDateTime, err := types.NewDateTime("2026-01-02T03:04:05Z")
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

request, err := reservenow.NewRequest(reservenow.RequestFields{
    Id:             idValue,
    ExpiryDateTime: expiryDateTime,
    ConnectorType:  nil,
    EvseId:         nil,
    IdToken:        idToken2,
    GroupIdToken:   nil,
    CustomData:     nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("id:", request.Id())
fmt.Println("expiryDateTime:", request.ExpiryDateTime())
fmt.Println("idToken:", request.IdToken())
```

Output:

```text
id: 1
expiryDateTime: 2026-01-02T03:04:05Z
idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Id` | `types.Integer` | Id is id, integer, 0 \<= val, 1..1. Spec: "Required. Id of reservation." |
| `ExpiryDateTime` | `types.DateTime` | ExpiryDateTime is expiryDateTime, dateTime, 1..1. Spec: "Required. Date and time at which the reservation expires." |
| `ConnectorType` | `*types.String20` | ConnectorType is connectorType, string\[0..20\], 0..1. Spec: "Optional. This field specifies the connector type. Values defined in Appendix as ConnectorEnumStringType." |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 0 \<= val, 0..1. Spec: "Optional. This contains ID of the evse to be reserved." |
| `IdToken` | `types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. The identifier for which the reservation is made." |
| `GroupIdToken` | `*types.IdTokenType` | GroupIdToken is groupIdToken, [types.IdTokenType], 0..1. Spec: "Optional. The group identifier for which the reservation is made." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.ReserveNowStatusEnumType` | Status is status, [types.ReserveNowStatusEnumType], 1..1. Spec: "Required. This indicates the success or failure of the reservation." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#Request) | Request is the OCPP 2.1 ReserveNowRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#NewRequest) | NewRequest returns the ReserveNowRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#RequestFields) | RequestFields holds the fields of a ReserveNowRequest message (section 1.69.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#Response) | Response is the OCPP 2.1 ReserveNowResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#NewResponse) | NewResponse returns the ReserveNowResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow#ResponseFields) | ResponseFields holds the fields of a ReserveNowResponse message (section 1.69.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/reservenow).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
[types.ReserveNowStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ReserveNowStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
