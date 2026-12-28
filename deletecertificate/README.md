# deletecertificate

```go
import "github.com/evcorehq/ocpp21messages/deletecertificate"
```

Package deletecertificate implements the OCPP 2.1 DeleteCertificate message
(Part 2, Messages, section 1.21): DeleteCertificateRequest and
DeleteCertificateResponse.

The request goes from the CSMS to the Charging Station. It deletes a certificate
from the station.

DeleteCertificateRequest (section 1.21.1): "Used by the CSMS to request deletion
of an installed certificate on a Charging Station."

DeleteCertificateResponse (section 1.21.2): "Response to a
DeleteCertificateRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
issuerNameHash, err := types.NewIdentifierString128("example")
if err != nil {
    fmt.Println(err)

    return
}

issuerKeyHash, err := types.NewString128("example")
if err != nil {
    fmt.Println(err)

    return
}

serialNumber, err := types.NewIdentifierString40("example")
if err != nil {
    fmt.Println(err)

    return
}

certificateHashData, err := types.NewCertificateHashDataType(
    types.CertificateHashDataTypeFields{
        HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
        IssuerNameHash: issuerNameHash,
        IssuerKeyHash:  issuerKeyHash,
        SerialNumber:   serialNumber,
        CustomData:     nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := deletecertificate.NewRequest(
    deletecertificate.RequestFields{
        CertificateHashData: certificateHashData,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("certificateHashData:", request.CertificateHashData())
```

Output:

```text
certificateHashData: CertificateHashDataType{hashAlgorithm: SHA256, issuerNameHash: example, issuerKeyHash: example, serialNumber: example}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateHashData` | `types.CertificateHashDataType` | CertificateHashData is certificateHashData, [types.CertificateHashDataType], 1..1. Spec: "Required. Indicates the certificate of which deletion is requested." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.DeleteCertificateStatusEnumType` | Status is status, [types.DeleteCertificateStatusEnumType], 1..1. Spec: "Required. Charging Station indicates if it can process the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#Request) | Request is the OCPP 2.1 DeleteCertificateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#NewRequest) | NewRequest returns the DeleteCertificateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#RequestFields) | RequestFields holds the fields of a DeleteCertificateRequest message (section 1.21.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#Response) | Response is the OCPP 2.1 DeleteCertificateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#NewResponse) | NewResponse returns the DeleteCertificateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate#ResponseFields) | ResponseFields holds the fields of a DeleteCertificateResponse message (section 1.21.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/deletecertificate).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateHashDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateHashDataType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.DeleteCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#DeleteCertificateStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
