# signcertificate

```go
import "github.com/evcorehq/ocpp21messages/signcertificate"
```

Package signcertificate implements the OCPP 2.1 SignCertificate message (Part 2,
Messages, section 1.82): SignCertificateRequest and SignCertificateResponse.

The request goes from the Charging Station to the CSMS. It asks for a signature
on a certificate signing request.

SignCertificateRequest (section 1.82.1): "Sent by the Charging Station to the
CSMS to request that the Certificate Authority signs the public key into a
certificate."

SignCertificateResponse (section 1.82.2): "Sent by the CSMS to the Charging
Station in response to the SignCertificateRequest message."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
csr, err := types.NewString5500("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := signcertificate.NewRequest(signcertificate.RequestFields{
    Csr:                 csr,
    CertificateType:     nil,
    RequestId:           nil,
    HashRootCertificate: nil,
    CustomData:          nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("csr:", request.Csr())
```

Output:

```text
csr: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Csr` | `types.String5500` | Csr is csr, string\[0..5500\], 1..1. Spec: "Required. The Charging Station SHALL send the public key in form of a Certificate Signing Request (CSR) as described in RFC 2986 \[22\] and then PEM encoded, using the SignCertificateRequest message." |
| `CertificateType` | `*types.CertificateSigningUseEnumType` | CertificateType is certificateType, [types.CertificateSigningUseEnumType], 0..1. Spec: "Optional. Indicates the type of certificate that is to be signed. When omitted the certificate is to be used for both the 15118 connection (if implemented) and the Charging Station to CSMS connection." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0..1. Spec: "Optional. (2.1) RequestId to match this message with the CertificateSignedRequest." |
| `HashRootCertificate` | `*types.CertificateHashDataType` | HashRootCertificate is hashRootCertificate, [types.CertificateHashDataType], 0..1. Spec: "Optional. (2.1) The hash of the root certificate to identify the PKI to use." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GenericStatusEnumType` | Status is status, [types.GenericStatusEnumType], 1..1. Spec: "Required. Specifies whether the CSMS can process the request." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#Request) | Request is the OCPP 2.1 SignCertificateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#NewRequest) | NewRequest returns the SignCertificateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#RequestFields) | RequestFields holds the fields of a SignCertificateRequest message (section 1.82.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#Response) | Response is the OCPP 2.1 SignCertificateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#NewResponse) | NewResponse returns the SignCertificateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate#ResponseFields) | ResponseFields holds the fields of a SignCertificateResponse message (section 1.82.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/signcertificate).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateHashDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateHashDataType
[types.CertificateSigningUseEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateSigningUseEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GenericStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GenericStatusEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
