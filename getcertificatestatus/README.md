# getcertificatestatus

```go
import "github.com/evcorehq/ocpp21messages/getcertificatestatus"
```

Package getcertificatestatus implements the OCPP 2.1 GetCertificateStatus
message (Part 2, Messages, section 1.26): GetCertificateStatusRequest and
GetCertificateStatusResponse.

The request goes from the Charging Station to the CSMS. It asks for the OCSP
revocation status of a certificate.

GetCertificateStatusRequest (section 1.26.1): "This contains the field
definition of the GetCertificateStatusRequest PDU sent by the Charging Station
to the CSMS."

GetCertificateStatusResponse (section 1.26.2): "This contains the field
definition of the GetCertificateStatusResponse PDU sent by the CSMS to the
Charging Station."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#hdr-Messages)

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

responderURL, err := types.NewString2000("example")
if err != nil {
    fmt.Println(err)

    return
}

oCSPRequestData, err := types.NewOCSPRequestDataType(
    types.OCSPRequestDataTypeFields{
        HashAlgorithm:  types.HashAlgorithmEnumTypeSHA256,
        IssuerNameHash: issuerNameHash,
        IssuerKeyHash:  issuerKeyHash,
        SerialNumber:   serialNumber,
        ResponderURL:   responderURL,
        CustomData:     nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := getcertificatestatus.NewRequest(
    getcertificatestatus.RequestFields{
        OcspRequestData: oCSPRequestData,
        CustomData:      nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("ocspRequestData:", request.OcspRequestData())
```

Output:

```text
ocspRequestData: OCSPRequestDataType{hashAlgorithm: SHA256, issuerNameHash: example, issuerKeyHash: example, serialNumber: example, responderURL: example}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `OcspRequestData` | `types.OCSPRequestDataType` | OcspRequestData is ocspRequestData, [types.OCSPRequestDataType], 1..1. Spec: "Required. Indicates the certificate of which the status is requested." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.GetCertificateStatusEnumType` | Status is status, [types.GetCertificateStatusEnumType], 1..1. Spec: "Required. This indicates whether the charging station was able to retrieve the OCSP certificate status." |
| `OcspResult` | `*types.String18000` | OcspResult is ocspResult, string\[0..18000\], 0..1. Spec: "Optional. (2.1) OCSPResponse class as defined in IETF RFC 6960. DER encoded (as defined in IETF RFC 6960), and then base64 encoded. MAY only be omitted when status is not Accepted. The minimum supported length is 18000. If a longer ocspResult is supported, then the supported length must be communicated in variable OCPPCommCtrlr.FieldLength\[ 'GetCertificateStatusResponse.ocspResult' \]." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#Request) | Request is the OCPP 2.1 GetCertificateStatusRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#NewRequest) | NewRequest returns the GetCertificateStatusRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#RequestFields) | RequestFields holds the fields of a GetCertificateStatusRequest message (section 1.26.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#Response) | Response is the OCPP 2.1 GetCertificateStatusResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#NewResponse) | NewResponse returns the GetCertificateStatusResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus#ResponseFields) | ResponseFields holds the fields of a GetCertificateStatusResponse message (section 1.26.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatestatus).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.GetCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#GetCertificateStatusEnumType
[types.OCSPRequestDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#OCSPRequestDataType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
