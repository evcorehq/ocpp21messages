# requestbatteryswap

```go
import "github.com/evcorehq/ocpp21messages/requestbatteryswap"
```

Package requestbatteryswap implements the OCPP 2.1 RequestBatterySwap message
(Part 2, Messages, section 1.65): RequestBatterySwapRequest and
RequestBatterySwapResponse.

The request goes from the CSMS to the Charging Station. It starts a battery swap
for an identifier.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#hdr-Messages)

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

request := requestbatteryswap.NewRequest(requestbatteryswap.RequestFields{
    RequestId:  requestId,
    IdToken:    idToken2,
    CustomData: nil,
})

fmt.Println("requestId:", request.RequestId())
fmt.Println("idToken:", request.IdToken())
```

Output:

```text
requestId: 1
idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 1..1. Spec: "Required. Request id to match with BatterySwapRequest." |
| `IdToken` | `types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. Id token of EV driver." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Accepted or rejected the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Additional info on status" |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#Request) | Request is the OCPP 2.1 RequestBatterySwapRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#NewRequest) | NewRequest returns the RequestBatterySwapRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#RequestFields) | RequestFields holds the fields of a RequestBatterySwapRequest message (section 1.65.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#Response) | Response is the OCPP 2.1 RequestBatterySwapResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#NewResponse) | NewResponse returns the RequestBatterySwapResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap#ResponseFields) | ResponseFields holds the fields of a RequestBatterySwapResponse message (section 1.65.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/requestbatteryswap).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
