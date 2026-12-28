# getcertificatechainstatus

```go
import "github.com/evcorehq/ocpp21messages/getcertificatechainstatus"
```

Package getcertificatechainstatus implements the OCPP 2.1
GetCertificateChainStatus message (Part 2, Messages, section 1.25):
GetCertificateChainStatusRequest and GetCertificateChainStatusResponse.

The request goes from the Charging Station to the CSMS. It asks for the
revocation status of a chain of certificates.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
urls, err := types.NewString2000("example")
if err != nil {
    fmt.Println(err)

    return
}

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

statusRequestInfo, err := types.NewCertificateStatusRequestInfoType(
    types.CertificateStatusRequestInfoTypeFields{
        Source:              types.CertificateStatusSourceEnumTypeCRL,
        Urls:                []types.String2000{urls},
        CertificateHashData: certificateHashData,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

request, err := getcertificatechainstatus.NewRequest(
    getcertificatechainstatus.RequestFields{
        CertificateStatusRequests: []types.CertificateStatusRequestInfoType{
            statusRequestInfo,
        },
        CustomData: nil,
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
| `CertificateStatusRequests` | `[]types.CertificateStatusRequestInfoType` | CertificateStatusRequests is certificateStatusRequests, [types.CertificateStatusRequestInfoType], 1..4. Spec: "Required. Certificate to check revocation status for." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateStatus` | `[]types.CertificateStatusType` | CertificateStatus is certificateStatus, [types.CertificateStatusType], 1..4. Spec: "Required. Status of the certificate revocation check." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#Request) | Request is the OCPP 2.1 GetCertificateChainStatusRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#NewRequest) | NewRequest returns the GetCertificateChainStatusRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#RequestFields) | RequestFields holds the fields of a GetCertificateChainStatusRequest message (section 1.25.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#Response) | Response is the OCPP 2.1 GetCertificateChainStatusResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#NewResponse) | NewResponse returns the GetCertificateChainStatusResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus#ResponseFields) | ResponseFields holds the fields of a GetCertificateChainStatusResponse message (section 1.25.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getcertificatechainstatus).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateStatusRequestInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateStatusRequestInfoType
[types.CertificateStatusType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateStatusType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
