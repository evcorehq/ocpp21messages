# getlocallistversion

```go
import "github.com/evcorehq/ocpp21messages/getlocallistversion"
```

Package getlocallistversion implements the OCPP 2.1 GetLocalListVersion message
(Part 2, Messages, section 1.32): GetLocalListVersionRequest and
GetLocalListVersionResponse.

The request goes from the CSMS to the Charging Station. It asks for the version
of the Local Authorization List.

GetLocalListVersionRequest (section 1.32.1): "This contains the field definition
of the GetLocalListVersionRequest PDU sent by the CSMS to the Charging Station.
No fields are defined."

GetLocalListVersionResponse (section 1.32.2): "This contains the field
definition of the GetLocalListVersionResponse PDU sent by the Charging Station
to CSMS in response to a GetLocalListVersionRequest."

The package reference also explains:

- [Messages](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#hdr-Messages)

## Example

ExampleNewRequest builds a request with its required fields. Build each field
with its constructor in ocpp21types.

```go
request := getlocallistversion.NewRequest(getlocallistversion.RequestFields{
    CustomData: nil,
})

fmt.Println("customData:", request.CustomData())
```

Output:

```text
customData: <nil>
```

## RequestFields

| Field | Type | What it holds |
| --- | --- | --- |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## ResponseFields

| Field | Type | What it holds |
| --- | --- | --- |
| `VersionNumber` | `types.Integer` | VersionNumber is versionNumber, integer, 1..1. Spec: "Required. This contains the current version number of the local authorization list in the Charging Station." |
| `CustomData` | `*types.CustomDataType` | CustomData is customData, [types.CustomDataType], 0..1. Part 2 leaves it out of the field tables, but "A CustomData element exists as an optional element in the JSON schemas of all types" (Part 2, DataTransfer, section 1). |

## Reference

| Name | What it is |
| --- | --- |
| [`Request`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#Request) | Request is the OCPP 2.1 GetLocalListVersionRequest message. |
| [`NewRequest`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#NewRequest) | NewRequest returns the GetLocalListVersionRequest message with the given fields. |
| [`RequestFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#RequestFields) | RequestFields holds the fields of a GetLocalListVersionRequest message (section 1.32.1). |
| [`Response`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#Response) | Response is the OCPP 2.1 GetLocalListVersionResponse message. |
| [`NewResponse`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#NewResponse) | NewResponse returns the GetLocalListVersionResponse message with the given fields. |
| [`ResponseFields`](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion#ResponseFields) | ResponseFields holds the fields of a GetLocalListVersionResponse message (section 1.32.2). |

The full reference is on [pkg.go.dev](https://pkg.go.dev/github.com/evcorehq/ocpp21messages/getlocallistversion).
This package is part of [`ocpp21messages`](../README.md).

_This file comes from the Go source: change the package comment or the example,
then run `make readmes`._

[types.CustomDataType]: https://pkg.go.dev/github.com/evcorehq/ocpp21types#CustomDataType
