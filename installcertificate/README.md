# installcertificate

```go
import "github.com/evcorehq/ocpp21messages/installcertificate"
```

Package installcertificate implements the OCPP 2.1 InstallCertificate message
(Part 2, Messages, section 1.41): InstallCertificateRequest and
InstallCertificateResponse.

The request goes from the CSMS to the Charging Station. It installs a root
certificate.

InstallCertificateRequest (section 1.41.1): "Used by the CSMS to request
installation of a certificate on a Charging Station. Note: This message is not
for installing a TLS client certificate in a charging station. The
CertificateSignedRequest mechanism is used for that."

InstallCertificateResponse (section 1.41.2): "The response to a
InstallCertificateRequest, sent by the Charging Station to the CSMS."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
certificateType := types.InstallCertificateUseEnumTypeV2GRootCertificate

certificate, err := types.NewString10000("example")
if err != nil {
    fmt.Println(err)

    return
}

request, err := installcertificate.NewRequest(
    installcertificate.RequestFields{
        CertificateType: certificateType,
        Certificate:     certificate,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("certificateType:", request.CertificateType())
fmt.Println("certificate:", request.Certificate())
```

Output:

```text
certificateType: V2GRootCertificate
certificate: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateType` | `types.InstallCertificateUseEnumType` | CertificateType is certificateType, [types.InstallCertificateUseEnumType], 1..1. Spec: "Required. Indicates the certificate type that is sent." |
| `Certificate` | `types.String10000` | Certificate is certificate, string\[0..10000\], 1..1. Spec: "Required. A PEM encoded X.509 certificate." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.InstallCertificateStatusEnumType` | Status is status, [types.InstallCertificateStatusEnumType], 1..1. Spec: "Required. Charging Station indicates if installation was successful." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#Request) | Request is the OCPP 2.1 InstallCertificateRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#NewRequest) | NewRequest returns the InstallCertificateRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#RequestFields) | RequestFields holds the fields of an InstallCertificateRequest message (section 1.41.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#Response) | Response is the OCPP 2.1 InstallCertificateResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#NewResponse) | NewResponse returns the InstallCertificateResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate#ResponseFields) | ResponseFields holds the fields of an InstallCertificateResponse message (section 1.41.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/installcertificate).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.InstallCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#InstallCertificateStatusEnumType
[types.InstallCertificateUseEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#InstallCertificateUseEnumType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
