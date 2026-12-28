# unpublishfirmware

```go
import "github.com/evcorehq/ocpp21messages/unpublishfirmware"
```

Package unpublishfirmware implements the OCPP 2.1 UnpublishFirmware message
(Part 2, Messages, section 1.87): UnpublishFirmwareRequest and
UnpublishFirmwareResponse.

The request goes from the CSMS to the Local Controller. It stops the offer of a
published firmware file.

UnpublishFirmwareRequest (section 1.87.1): "This contains the field definition
of the UnpublishFirmwareRequest PDU sent by the CSMS to the Charging Station."

UnpublishFirmwareResponse (section 1.87.2): "This contains the field definition
of the UnpublishFirmwareResponse PDU sent by the Charging Station to the CSMS in
response to a UnpublishFirmwareRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
checksum, err := types.NewIdentifierString32("example")
if err != nil {
    fmt.Println(err)

    return
}

request := unpublishfirmware.NewRequest(unpublishfirmware.RequestFields{
    Checksum:   checksum,
    CustomData: nil,
})

fmt.Println("checksum:", request.Checksum())
```

Output:

```text
checksum: example
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Checksum` | `types.IdentifierString32` | Checksum is checksum, identifierString\[0..32\], 1..1. Spec: "Required. The MD5 checksum over the entire firmware file as a hexadecimal string of length 32." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `Status` | `types.UnpublishFirmwareStatusEnumType` | Status is status, [types.UnpublishFirmwareStatusEnumType], 1..1. Spec: "Required. Indicates whether the Local Controller succeeded in unpublishing the firmware." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#Request) | Request is the OCPP 2.1 UnpublishFirmwareRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#NewRequest) | NewRequest returns the UnpublishFirmwareRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#RequestFields) | RequestFields holds the fields of an UnpublishFirmwareRequest message (section 1.87.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#Response) | Response is the OCPP 2.1 UnpublishFirmwareResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#NewResponse) | NewResponse returns the UnpublishFirmwareResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware#ResponseFields) | ResponseFields holds the fields of an UnpublishFirmwareResponse message (section 1.87.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/unpublishfirmware).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
[types.UnpublishFirmwareStatusEnumType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#UnpublishFirmwareStatusEnumType
