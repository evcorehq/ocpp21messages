# requeststarttransaction

```go
import "github.com/evcorehq/ocpp21messages/requeststarttransaction"
```

Package requeststarttransaction implements the OCPP 2.1 RequestStartTransaction
message (Part 2, Messages, section 1.66): RequestStartTransactionRequest and
RequestStartTransactionResponse.

The request goes from the CSMS to the Charging Station. It asks the station to
start a transaction.

RequestStartTransactionRequest (section 1.66.1): "This contains the field
definitions of the RequestStartTransactionRequest PDU sent to Charging Station
by CSMS."

RequestStartTransactionResponse (section 1.66.2): "This contains the field
definitions of the RequestStartTransactionResponse PDU sent from Charging
Station to CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
const (
    remoteStartIdNumber = 1
)

remoteStartId, err := types.NewInteger(remoteStartIdNumber)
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

request, err := requeststarttransaction.NewRequest(
    requeststarttransaction.RequestFields{
        EvseId:          nil,
        RemoteStartId:   remoteStartId,
        IdToken:         idToken2,
        ChargingProfile: nil,
        GroupIdToken:    nil,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("remoteStartId:", request.RemoteStartId())
fmt.Println("idToken:", request.IdToken())
```

Output:

```text
remoteStartId: 1
idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `EvseId` | `*types.Integer` | EvseId is evseId, integer, 1 \<= val, 0..1. Spec: "Optional. Number of the EVSE on which to start the transaction. EvseId SHALL be > 0" |
| `RemoteStartId` | `types.Integer` | RemoteStartId is remoteStartId, integer, 1..1. Spec: "Required. Id given by the server to this start request. The Charging Station will return this in the TransactionEventRequest, letting the server know which transaction was started for this request. Use to start a transaction." |
| `IdToken` | `types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. The identifier that the Charging Station must use to start a transaction." |
| `ChargingProfile` | `*types.ChargingProfileType` | ChargingProfile is chargingProfile, [types.ChargingProfileType], 0..1. Spec: "Optional. Charging Profile to be used by the Charging Station for the requested transaction. ChargingProfilePurpose MUST be set to TxProfile" |
| `GroupIdToken` | `*types.IdTokenType` | GroupIdToken is groupIdToken, [types.IdTokenType], 0..1. Spec: "Optional. The groupIdToken is only relevant when the transaction is to be started on an EVSE for which a reservation for groupIdToken is active, and the configuration variable AuthorizeRemoteStart = false (otherwise the AuthorizeResponse could return the groupIdToken)." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.RequestStartStopStatusEnumType` | Status is status, [types.RequestStartStopStatusEnumType], 1..1. Spec: "Required. Status indicating whether the Charging Station accepts the request to start a transaction." |
| `TransactionId` | `*types.IdentifierString36` | TransactionId is transactionId, identifierString\[0..36\], 0..1. Spec: "Optional. When the transaction was already started by the Charging Station before the RequestStartTransactionRequest was received, for example: cable plugged in first. This contains the transactionId of the already started transaction." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#Request) | Request is the OCPP 2.1 RequestStartTransactionRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#NewRequest) | NewRequest returns the RequestStartTransactionRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#RequestFields) | RequestFields holds the fields of a RequestStartTransactionRequest message (section 1.66.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#Response) | Response is the OCPP 2.1 RequestStartTransactionResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#NewResponse) | NewResponse returns the RequestStartTransactionResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction#ResponseFields) | ResponseFields holds the fields of a RequestStartTransactionResponse message (section 1.66.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requeststarttransaction).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.ChargingProfileType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#ChargingProfileType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
[types.RequestStartStopStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#RequestStartStopStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
