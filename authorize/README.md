# authorize

```go
import "github.com/evcorehq/ocpp21messages/authorize"
```

Package authorize implements the OCPP 2.1 Authorize message (Part 2, Messages,
section 1.3): AuthorizeRequest and AuthorizeResponse.

The request goes from the Charging Station to the CSMS. It asks whether an
identifier may charge.

AuthorizeRequest (section 1.3.1): "This contains the field definition of the
AuthorizeRequest PDU sent by the Charging Station to the CSMS."

AuthorizeResponse (section 1.3.2): "This contains the field definition of the
AuthorizeResponse PDU sent by the CSMS to the Charging Station in response to an
AuthorizeRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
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

request, err := authorize.NewRequest(authorize.RequestFields{
    Certificate:                 nil,
    IdToken:                     idToken2,
    Iso15118CertificateHashData: nil,
    CustomData:                  nil,
})
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("idToken:", request.IdToken())
```

Output:

```text
idToken: IdTokenType{idToken: 04A1B2C3, type: ISO14443}
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Certificate` | `*types.String10000` | Certificate is certificate, string\[0..10000\], 0..1. Spec: "Optional. (2.1) The X.509 certificate chain presented by EV and encoded in PEM format. Order of certificates in chain is from leaf up to (but excluding) root certificate. Only needed in case of central contract validation when Charging Station cannot validate the contract certificate." |
| `IdToken` | `types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 1..1. Spec: "Required. This contains the identifier that needs to be authorized." |
| `Iso15118CertificateHashData` | `[]types.OCSPRequestDataType` | Iso15118CertificateHashData is iso15118CertificateHashData, [types.OCSPRequestDataType], 0..4. Spec: "Optional. Contains the information needed to verify the EV Contract Certificate via OCSP. Not needed if certificate is provided." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CertificateStatus` | `*types.AuthorizeCertificateStatusEnumType` | CertificateStatus is certificateStatus, [types.AuthorizeCertificateStatusEnumType], 0..1. Spec: "Optional. Certificate status information. - if all certificates are valid: return 'Accepted'. - if one of the certificates was revoked, return 'CertificateRevoked'." |
| `AllowedEnergyTransfer` | `[]types.EnergyTransferModeEnumType` | AllowedEnergyTransfer is allowedEnergyTransfer, [types.EnergyTransferModeEnumType], 0..\*. Spec: "Optional. (2.1) List of allowed energy transfer modes the EV can choose from. If omitted this defaults to charging only." |
| `IdTokenInfo` | `types.IdTokenInfoType` | IdTokenInfo is idTokenInfo, [types.IdTokenInfoType], 1..1. Spec: "Required. This contains information about authorization status, expiry and group id." |
| `Tariff` | `*types.TariffType` | Tariff is tariff, [types.TariffType], 0..1. Spec: "Optional. (2.1) Tariff for this idToken." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#Request) | Request is the OCPP 2.1 AuthorizeRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#NewRequest) | NewRequest returns the AuthorizeRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#RequestFields) | RequestFields holds the fields of an AuthorizeRequest message (section 1.3.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#Response) | Response is the OCPP 2.1 AuthorizeResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#NewResponse) | NewResponse returns the AuthorizeResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize#ResponseFields) | ResponseFields holds the fields of an AuthorizeResponse message (section 1.3.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/authorize).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.AuthorizeCertificateStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#AuthorizeCertificateStatusEnumType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.EnergyTransferModeEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#EnergyTransferModeEnumType
[types.IdTokenInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenInfoType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
[types.OCSPRequestDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#OCSPRequestDataType
[types.TariffType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#TariffType
