# getinstalledcertificateids

```go
import "github.com/evcorehq/ocpp21messages/getinstalledcertificateids"
```

Package getinstalledcertificateids implements the OCPP 2.1
GetInstalledCertificateIds message (Part 2, Messages, section 1.31):
GetInstalledCertificateIdsRequest and GetInstalledCertificateIdsResponse.

The request goes from the CSMS to the Charging Station. It lists the
certificates installed in the station.

GetInstalledCertificateIdsRequest (section 1.31.1): "Used by the CSMS to request
an overview of the installed certificates on a Charging Station."

GetInstalledCertificateIdsResponse (section 1.31.2): "Response to a
GetInstalledCertificateIDsRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request, err := getinstalledcertificateids.NewRequest(
    getinstalledcertificateids.RequestFields{
        CertificateType: nil,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateType` | `[]types.GetCertificateIdUseEnumType` | CertificateType is certificateType, [types.GetCertificateIdUseEnumType], 0..\*. Spec: "Optional. Indicates the type of certificates requested. When omitted, all certificate types are requested." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GetInstalledCertificateStatusEnumType` | Status is status, [types.GetInstalledCertificateStatusEnumType], 1..1. Spec: "Required. Charging Station indicates if it can process the request." |
| `CertificateHashDataChain` | `[]types.CertificateHashDataChainType` | CertificateHashDataChain is certificateHashDataChain, [types.CertificateHashDataChainType], 0..\*. Spec: "Optional. The Charging Station includes the Certificate information for each available certificate." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#Request) | Request is the OCPP 2.1 GetInstalledCertificateIdsRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#NewRequest) | NewRequest returns the GetInstalledCertificateIdsRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#RequestFields) | RequestFields holds the fields of a GetInstalledCertificateIdsRequest message (section 1.31.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#Response) | Response is the OCPP 2.1 GetInstalledCertificateIdsResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#NewResponse) | NewResponse returns the GetInstalledCertificateIdsResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids#ResponseFields) | ResponseFields holds the fields of a GetInstalledCertificateIdsResponse message (section 1.31.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getinstalledcertificateids).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateHashDataChainType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateHashDataChainType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GetCertificateIdUseEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetCertificateIdUseEnumType
[types.GetInstalledCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetInstalledCertificateStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
