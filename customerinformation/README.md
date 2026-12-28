# customerinformation

```go
import "github.com/evcorehq/ocpp21messages/customerinformation"
```

Package customerinformation implements the OCPP 2.1 CustomerInformation message
(Part 2, Messages, section 1.19): CustomerInformationRequest and
CustomerInformationResponse.

The request goes from the CSMS to the Charging Station. It asks for the data the
station holds about a customer, or clears it.

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#hdr-Messages)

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

request, err := customerinformation.NewRequest(
    customerinformation.RequestFields{
        RequestId:           requestId,
        Report:              true,
        Clear:               true,
        CustomerIdentifier:  nil,
        IdToken:             nil,
        CustomerCertificate: nil,
        CustomData:          nil,
    },
)
if err != nil {
    fmt.Println(err)

    return
}

fmt.Println("requestId:", request.RequestId())
```

Output:

```text
requestId: 1
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `RequestId` | `types.Integer` | RequestId is requestId, integer, 0 \<= val, 1..1. Spec: "Required. The Id of the request." |
| `Report` | `bool` | Report is report, boolean, 1..1. Spec: "Required. Flag indicating whether the Charging Station should return NotifyCustomerInformationRequest messages containing information about the customer referred to." |
| `Clear` | `bool` | Clear is clear, boolean, 1..1. Spec: "Required. Flag indicating whether the Charging Station should clear all information about the customer referred to." |
| `CustomerIdentifier` | `*types.String64` | CustomerIdentifier is customerIdentifier, string\[0..64\], 0..1. Spec: "Optional. A (e.g. vendor specific) identifier of the customer this request refers to. This field contains a custom identifier other than IdToken and Certificate. One of the possible identifiers (customerIdentifier, customerIdToken or customerCertificate) should be in the request message." |
| `IdToken` | `*types.IdTokenType` | IdToken is idToken, [types.IdTokenType], 0..1. Spec: "Optional. The IdToken of the customer this request refers to. One of the possible identifiers (customerIdentifier, customerIdToken or customerCertificate) should be in the request message." |
| `CustomerCertificate` | `*types.CertificateHashDataType` | CustomerCertificate is customerCertificate, [types.CertificateHashDataType], 0..1. Spec: "Optional. The Certificate of the customer this request refers to. One of the possible identifiers (customerIdentifier, customerIdToken or customerCertificate) should be in the request message." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.CustomerInformationStatusEnumType` | Status is status, [types.CustomerInformationStatusEnumType], 1..1. Spec: "Required. Indicates whether the request was accepted." |
| `StatusInfo` | `*types.StatusInfoType` | StatusInfo is statusInfo, [types.StatusInfoType], 0..1. Spec: "Optional. Detailed status information." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#Request) | Request is the OCPP 2.1 CustomerInformationRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#NewRequest) | NewRequest returns the CustomerInformationRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#RequestFields) | RequestFields holds the fields of a CustomerInformationRequest message (section 1.19.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#Response) | Response is the OCPP 2.1 CustomerInformationResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#NewResponse) | NewResponse returns the CustomerInformationResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation#ResponseFields) | ResponseFields holds the fields of a CustomerInformationResponse message (section 1.19.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/customerinformation).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CertificateHashDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CertificateHashDataType
[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.CustomerInformationStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomerInformationStatusEnumType
[types.IdTokenType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#IdTokenType
[types.StatusInfoType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#StatusInfoType
