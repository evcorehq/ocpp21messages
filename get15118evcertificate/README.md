# get15118evcertificate

```go
import "github.com/evcorehq/ocpp21messages/get15118evcertificate"
```

Package get15118evcertificate implements the OCPP 2.1 Get15118EVCertificate
message (Part 2, Messages, section 1.23): Get15118EVCertificateRequest and
Get15118EVCertificateResponse.

The request goes from the Charging Station to the CSMS. It asks for an ISO 15118
contract certificate for the vehicle.

Get15118EVCertificateRequest (section 1.23.1): "This message is sent by the
Charging Station to the CSMS if an ISO 15118 vehicle selects the service
Certificate installation. NOTE: This message is based on
CertificateInstallationReq Res from ISO 15118 2."

Get15118EVCertificateResponse (section 1.23.2): "Response message from CSMS to
Charging Station containing the status and optionally new certificate. NOTE:
This message is based on CertificateInstallationReq Res from ISO 15118-2."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
iso15118SchemaVersion, err := types.NewString50("example")
if err != nil {
    fmt.Println(err)

    return
}

exiRequest, err := types.NewString11000("example")
if err != nil {
    fmt.Println(err)

    return
}

action := types.CertificateActionEnumTypeInstall

request, err := get15118evcertificate.NewRequest(
    get15118evcertificate.RequestFields{
        Iso15118SchemaVersion:            iso15118SchemaVersion,
        Action:                           action,
        ExiRequest:                       exiRequest,
        MaximumContractCertificateChains: nil,
        PrioritizedEMAIDs:                nil,
        CustomData:                       nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("iso15118SchemaVersion:", request.Iso15118SchemaVersion())
fmt.Println("action:", request.Action())
fmt.Println("exiRequest:", request.ExiRequest())
```

Output:

```text
iso15118SchemaVersion: example
action: Install
exiRequest: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Iso15118SchemaVersion` | `types.String50` | Iso15118SchemaVersion is iso15118SchemaVersion, string\[0..50\], 1..1. Spec: "Required. Schema version currently used for the 15118 session between EV and Charging Station. Needed for parsing of the EXI stream by the CSMS." |
| `Action` | `types.CertificateActionEnumType` | Action is action, [types.CertificateActionEnumType], 1..1. Spec: "Required. Defines whether certificate needs to be installed or updated." |
| `ExiRequest` | `types.String11000` | ExiRequest is exiRequest, string\[0..11000\], 1..1. Spec: "Required. (2.1) Raw CertificateInstallationReq request from EV, Base64 encoded. Extended to support ISO 15118-20 certificates. The minimum supported length is 11000. If a longer exiRequest is supported, then the supported length must be communicated in variable OCPPCommCtrlr.FieldLength\[ 'Get15118EVCertificateRequest.exiRequest' \]." |
| `MaximumContractCertificateChains` | `*types.Integer` | MaximumContractCertificateChains is maximumContractCertificateChains, integer, 0 \<= val, 0..1. Spec: "Optional. (2.1) Absent during ISO 15118-2 session. Required during ISO 15118-20 session. Maximum number of contracts that EV wants to install." |
| `PrioritizedEMAIDs` | `[]types.IdentifierString255` | PrioritizedEMAIDs is prioritizedEMAIDs, identifierString\[0..255\], 0..8. Spec: "Optional. (2.1) Absent during ISO 15118-2 session. Optional during ISO 15118-20 session. List of EMAIDs for which contract certificates must be requested first, in case there are more certificates than allowed by maximumContractCertificateChains." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.Iso15118EVCertificateStatusEnumType` | Status is status, [types.Iso15118EVCertificateStatusEnumType], 1..1. Spec: "Required. Indicates whether the message was processed properly." |
| `ExiResponse` | `types.String17000` | ExiResponse is exiResponse, string\[0..17000\], 1..1. Spec: "Required. (2/1) Raw CertificateInstallationRes response for the EV, Base64 encoded. Extended to support ISO 15118-20 certificates. The minimum supported length is 17000. If a longer exiResponse is supported, then the supported length must be communicated in variable OCPPCommCtrlr.FieldLength\[ 'Get15118EVCertificateResponse.exiResponse' \]." |
| `RemainingContracts` | `*types.Integer` | RemainingContracts is remainingContracts, integer, 0 \<= val, 0..1. Spec: "Optional. (2.1) Number of contracts that can be retrieved with additional requests." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#Request) | Request is the OCPP 2.1 Get15118EVCertificateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#NewRequest) | NewRequest returns the Get15118EVCertificateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#RequestFields) | RequestFields holds the fields of a Get15118EVCertificateRequest message (section 1.23.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#Response) | Response is the OCPP 2.1 Get15118EVCertificateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#NewResponse) | NewResponse returns the Get15118EVCertificateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate#ResponseFields) | ResponseFields holds the fields of a Get15118EVCertificateResponse message (section 1.23.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/get15118evcertificate).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateActionEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateActionEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.Iso15118EVCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#Iso15118EVCertificateStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
