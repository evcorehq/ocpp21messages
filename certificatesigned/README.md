# certificatesigned

```go
import "github.com/evcorehq/ocpp21messages/certificatesigned"
```

Package certificatesigned implements the OCPP 2.1 CertificateSigned message
(Part 2, Messages, section 1.7): CertificateSignedRequest and
CertificateSignedResponse.

The request goes from the CSMS to the Charging Station. It delivers the
certificate that the station asked for with SignCertificate.

CertificateSignedRequest (section 1.7.1): "This contains the field definition of
the CertificateSignedRequest PDU sent by the CSMS to the Charging Station."

CertificateSignedResponse (section 1.7.2): "This contains the field definition
of the CertificateSignedResponse PDU sent by the Charging Station to the CSMS in
response to a CertificateSignedRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
certificateChain, err := types.NewString10000("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := certificatesigned.NewRequest(
    certificatesigned.RequestFields{
        CertificateChain: certificateChain,
        CertificateType:  nil,
        RequestId:        nil,
        CustomData:       nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("certificateChain:", request.CertificateChain())
```

Output:

```text
certificateChain: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateChain` | `types.String10000` | CertificateChain is certificateChain, string\[0..10000\], 1..1. Spec: "Required. The signed PEM encoded X.509 certificate. This SHALL also contain the necessary sub CA certificates, when applicable. The order of the bundle follows the certificate chain, starting from the leaf certificate. The Configuration Variable MaxCertificateChainSize can be used to limit the maximum size of this field." |
| `CertificateType` | `*types.CertificateSigningUseEnumType` | CertificateType is certificateType, [types.CertificateSigningUseEnumType], 0..1. Spec: "Optional. Indicates the type of the signed certificate that is returned. When omitted the certificate is used for both the 15118 connection (if implemented) and the Charging Station to CSMS connection. This field is required when a typeOfCertificate was included in the SignCertificateRequest that requested this certificate to be signed AND both the 15118 connection and the Charging Station connection are implemented." |
| `RequestId` | `*types.Integer` | RequestId is requestId, integer, 0..1. Spec: "Optional. (2.1) RequestId to correlate this message with the SignCertificateRequest." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.CertificateSignedStatusEnumType` | Status is status, [types.CertificateSignedStatusEnumType], 1..1. Spec: "Required. Returns whether certificate signing has been accepted, otherwise rejected." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#Request) | Request is the OCPP 2.1 CertificateSignedRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#NewRequest) | NewRequest returns the CertificateSignedRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#RequestFields) | RequestFields holds the fields of a CertificateSignedRequest message (section 1.7.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#Response) | Response is the OCPP 2.1 CertificateSignedResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#NewResponse) | NewResponse returns the CertificateSignedResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned#ResponseFields) | ResponseFields holds the fields of a CertificateSignedResponse message (section 1.7.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/certificatesigned).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateSignedStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateSignedStatusEnumType
[types.CertificateSigningUseEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateSigningUseEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
